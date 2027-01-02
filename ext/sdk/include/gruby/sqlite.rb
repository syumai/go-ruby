require "gruby_sqlite3"

module SQLite3
  # Both engines come from the pinned source gem. File connections keep
  # using the guest VFS. Request the packaged URI behavior explicitly
  # because the WASI build does not enable it globally.
  remove_const(:SQLITE_PACKAGED_LIBRARIES)
  SQLITE_PACKAGED_LIBRARIES = NativeMemory.packaged_version == SQLITE_VERSION_NUMBER
  raise LoadError, "SQLite version mismatch" unless SQLITE_PACKAGED_LIBRARIES
  # Guest Ractors own separate VMs and separate memory database handles.
  def self.ractor_safe?
    !!defined?(Ractor::Guest) && NativeMemory.respond_to?(:ractor_safe) && NativeMemory.ractor_safe
  end
  module GuestURI
    private
    def open_v2(file, mode, vfs)
      mode |= Constants::Open::URI if file.start_with?("file:")
      super(file, mode, vfs)
    end
  end
  Database.prepend(GuestURI)

  # Reclaim unreachable handles outside GC. A finalizer must never re-enter
  # the extension while another call is using its frame.
  module MemoryHandles
    @owners = ObjectSpace::WeakMap.new
    @databases = {}
    @statements = {}
    @backups = {}
    if defined?(GuestProcess) && GuestProcess.respond_to?(:after_copy)
      GuestProcess.after_copy do
        # A fresh extension starts numbering handles from one again.
        # Inherited wrappers must never close or query a new allocation.
        @owners.each_pair do |id, owner|
          owner.instance_variable_set(@backups.key?(id) ? :@handle : :@native_id, nil)
        end
        @owners = ObjectSpace::WeakMap.new
        @databases.clear
        @statements.clear
        @backups.clear
      end
    end
    class << self
      # SQLite's prepare, bind and result APIs take a signed C int length.
      # Check in the guest before copying a potentially huge string across the bridge.
      def check_byte_length(value)
        raise RangeError, "string length exceeds INT_MAX" if value.bytesize > 0x7fff_ffff
      end

      def open(owner)
        collect if @databases.size + @statements.size >= 16
        id = NativeMemory.open
        @databases[id] = true
        @owners[id] = owner
        id
      end

      def backup(owner, dst, dst_name, src, src_name)
        collect if @backups.size >= 16
        id = NativeMemory.backup_init(dst, dst_name, src, src_name)
        @backups[id] = dst
        @owners[id] = owner
        id
      end

      def finish(id)
        @backups.delete(id)
        NativeMemory.backup_finish(id)
      end

      def prepare(owner, db, sql, authorizer)
        collect if @statements.size >= 64
        id, rest = if authorizer
          NativeMemory.authorized_prepare(db, sql, authorizer)
        else
          NativeMemory.prepare(db, sql)
        end
        return [nil, rest] unless id
        @statements[id] = db
        @owners[id] = owner
        [id, rest]
      end

      def close_statement(id)
        NativeMemory.close_stmt(id)
        @statements.delete(id)
      end

      def disconnect(id)
        NativeMemory.disconnect(id)
        @databases.delete(id)
        @backups.delete_if { |_, db| id == db }
      end

      private
      def collect
        GC.start
        @backups.keys.each { |id| finish(id) unless @owners[id] }
        @statements.keys.each { |id| close_statement(id) unless @owners[id] }
        @databases.keys.each { |id| disconnect(id) unless @owners[id] }
      end
    end
  end
  private_constant :MemoryHandles

  module MemoryDatabase
    attr_reader :native_id
    def open_v2(*)
      raise SQLite3::Exception, "database is already open" if @native_id
      @native_id = MemoryHandles.open(self)
    end
    def enable_load_extension(enabled)
      NativeMemory.enable_load_extension(@native_id, enabled)
      self
    end
    def load_extension_internal(name)
      NativeMemory.load_extension_internal(@native_id, name)
      self
    end
    private :load_extension_internal
    def track_backup(backup)
      (@staged ||= ObjectSpace::WeakMap.new)[backup] = true
    end
    private :track_backup
    def close
      if @staged
        active = @staged.keys
        if active.any?(&:running?)
          raise SQLite3::Exception, "cannot close a database while a backup to it is running a step"
        end
        active.each(&:finish)
      end
      @guest_schemas&.keys&.each { |name| detach_guest(name) }
      MemoryHandles.disconnect(@native_id) if @native_id
      @native_id = nil
      self
    end
    def closed? = @native_id.nil?
    def trace(handler = nil, &block)
      raise SQLite3::Exception, "cannot use a closed database" if closed?
      @trace_handler = handler || block
      self
    end
    def authorized? = !!@authorizer
    def interrupt
      raise SQLite3::Exception, "cannot use a closed database" if closed?
      NativeMemory.interrupt(@native_id)
      self
    end
    def authorizer=(handler)
      raise SQLite3::Exception, "cannot use a closed database" if closed?
      @authorizer = handler
    end
    def define_function(name, &block)
      define_function_with_flags(name, Constants::TextRep::UTF8, &block)
    end
    def define_function_with_flags(name, flags, &block)
      raise ArgumentError, "no block given" unless block
      raise SQLite3::Exception, "cannot use a closed database" if closed?
      id = NativeMemory.register_function(@native_id, name, block.arity, flags)
      (@handlers ||= {})[id] = block
      self
    end
    def define_aggregator2(factory, name)
      raise SQLite3::Exception, "cannot use a closed database" if closed?
      arity = factory.respond_to?(:arity) ? factory.arity : -1
      slot = NativeMemory.register_function(@native_id, name, arity, nil)
      (@handlers ||= {})[slot] = factory
      self
    end
    private :define_aggregator2

    # A single native evaluation may run many independent aggregate
    # instances. Keep Ruby references in this frame, including on throw.
    class Evaluation
      def initialize(db, handlers)
        @db, @handlers = db, handlers
        @instances = {}
        @next = 0
      end
      # Opaque handles stay rooted in the guest for this evaluation. The
      # synchronous copy never retains a pointer into the guest across GC.
      Buffer = Struct.new(:bytes)
      def __sql_receive(length, text)
        bytes = "\0".b * length
        NativeMemory.receive(@db.native_id, bytes)
        bytes.force_encoding(Encoding::UTF_8) if text
        @transferred = true
        Buffer.new(bytes)
      end
      def transferred? = @transferred
      def unwrap(item) = Buffer === item ? item.bytes : item
      def arguments(args) = args.map! { |item| unwrap(item) }
      def clear = @instances.clear
      # Like aggregator.c, root the handler in a separate Ruby object
      # allocated after the factory returns. Construction can raise or be
      # interrupted before the instance is published to the native callback.
      AggregateInstance = Struct.new(:handler)
      def __sql_new(slot)
        id = (@next += 1)
        @instances[id] = AggregateInstance.new(@handlers.fetch(slot).new)
        id
      end
      def __sql_step(id, args)
        @instances.fetch(id).handler.step(*arguments(args).each(&:freeze))
        nil
      end
      def __sql_final(id)
        result = @instances.delete(id).handler.finalize
        @db.send(:__sql_result, result)
      end
      def __sql_compare(slot, a, b) = @db.send(:__sql_compare, slot, unwrap(a), unwrap(b))
      def __sql_function(slot, args) = @db.send(:__sql_function, slot, arguments(args))
      def __sql_authorize(*args) = @db.send(:__sql_authorize, *arguments(args))
      def __sql_trace(sql) = @db.send(:__sql_trace, unwrap(sql))
    end
    def evaluation = Evaluation.new(self, @handlers)
    def collation(name, comparator)
      raise SQLite3::Exception, "cannot use a closed database" if closed?
      raise FrozenError, "frozen database" if frozen?
      key = String.new(name).downcase(:ascii)
      @collation_slots ||= {}
      @handlers ||= {}
      id = NativeMemory.register_collation(@native_id, name, !comparator.nil?)
      @handlers.delete(@collation_slots.delete(key))
      if comparator
        @collation_slots[key] = id
        @handlers[id] = comparator
      end
      @collations[name] = comparator
      self
    end
    def __sql_compare(slot, left, right)
      args = [left, right].map do |str|
        str.force_encoding(Encoding::UTF_8)
        Encoding.default_internal ? str.encode(Encoding.default_internal) : str
      end
      @handlers.fetch(slot).compare(*args)
    end
    private :__sql_compare
    def callback_mask
      (@trace_handler ? 1 : 0) | (@authorizer ? 2 : 0) | (@handlers ? 8 : 0)
    end
    def __sql_trace(sql)
      @trace_handler.call(sql)
      nil
    end
    def __sql_authorize(*args) = @authorizer.call(*args)
    def __sql_function(slot, args)
      result = @handlers.fetch(slot).call(*args.each(&:freeze))
      __sql_result(result)
    end
    def __sql_result(result)
      MemoryHandles.check_byte_length(result) if String === result
      result = result.b if SQLite3::Blob === result
      return NativeMemory.supply(@native_id, result) if String === result && result.bytesize > 24576
      case result
      when nil, Float, String then result
      when Integer then result.bit_length > 63 ? result.to_f : result
      else raise RuntimeError, "can't return #{result.class}"
      end
    end
    def exec_batch(sql, hashes)
      frame = evaluation
      rows = NativeMemory.callback_batch(@native_id, sql, frame, callback_mask | (hashes ? 4 : 0))
      return rows unless frame.transferred?
      rows.each do |row|
        if Hash === row
          row.transform_keys! { |key| frame.unwrap(key) }
          row.transform_values! { |value| frame.unwrap(value) }
        else
          frame.arguments(row)
        end
      end
    ensure
      frame&.clear
    end
    private :__sql_result, :__sql_trace, :__sql_authorize, :__sql_function, :exec_batch
    def transaction_active? = NativeMemory.transaction_active_p(@native_id)
    def changes = NativeMemory.changes(@native_id)
    def total_changes = NativeMemory.total_changes(@native_id)
    def last_insert_row_id = NativeMemory.last_insert_row_id(@native_id)
    def errmsg = NativeMemory.errmsg(@native_id)
    def errcode = NativeMemory.errcode_(@native_id)
    def serialize(schema = nil)
      NativeMemory.serialize(@native_id, schema)
    end
    def untrack_backup(backup)
      @staged.delete(backup)
    end
    private :untrack_backup
    def deserialize(data, schema = nil)
      raise BusyException, "cannot deserialize with an unfinished backup" if @staged && @staged.size > 0
      bytes = String.try_convert(data)
      if @trace_handler
        NativeMemory.traced_deserialize(@native_id, bytes, schema, self)
      else
        NativeMemory.deserialize(@native_id, bytes, schema)
      end
      self
    end
    def statement_timeout=(value)
      NativeMemory.set_statement_timeout(@native_id, value)
      self
    end
    def extended_result_codes=(value)
      NativeMemory.set_extended_result_codes(@native_id, value)
      self
    end
    def busy_timeout=(value)
      NativeMemory.set_busy_timeout(@native_id, value)
      self
    end
    # Only the guest VFS may open files. Keep the host connection on a
    # private in-memory snapshot until an explicit detach or close.
    ATTACH_SQL = /\A\s*ATTACH(?:\s+DATABASE)?\s+'((?:[^'\0]|'')+)'\s+AS\s+(['"]?)([a-z_][a-z0-9_]{0,62})\2\s*;?\s*\z/i
    DETACH_SQL = /\A\s*DETACH(?:\s+DATABASE)?\s+(['"]?)([a-z_][a-z0-9_]{0,62})\1\s*;?\s*\z/i
    GuestSchema = Struct.new(:path, :file, :stat, :version, :image)

    def filename(schema = "main")
      @guest_schemas&.fetch(schema.to_s.downcase, nil)&.path || ""
    end

    def execute(sql, bind_vars = [], &block)
      return super unless sql.is_a?(String) && !@authorizer && !@trace_handler
      # SQLite accepts arbitrary bytes in identifiers. Avoid regexp matching
      # on ordinary queries and leave non-ASCII SQL to the upstream parser.
      case sql.getbyte(0)
      when 65, 97, 68, 100, 9..13, 32 # A, a, D, d, whitespace
        return super unless sql.ascii_only? && bind_vars == []
      else
        return super
      end
      if (match = ATTACH_SQL.match(sql))
        path = match[1].gsub("''", "'")
        return super unless path.start_with?("/tmp/") && File.file?(path)
        path = File.realpath(path)
        return super unless path.start_with?("/tmp/") && NativeMemory.can_deserialize
        attach_guest(path.freeze, match[3].downcase)
      elsif (match = DETACH_SQL.match(sql)) && @guest_schemas&.key?(match[2].downcase)
        detach_guest(match[2].downcase)
      else
        return super
      end
      []
    end

    def copy_schema(dst, dst_name, src, src_name)
      backup = Backup.new(dst, dst_name, src, src_name)
      raise BusyException, "database backup incomplete" unless backup.step(-1) == Constants::ErrorCode::DONE
    ensure
      backup&.finish
    end

    def attach_guest(path, name)
      @guest_schemas ||= {}
      stat = File.stat(path)
      if stat.size > 64000 || File.exist?("#{path}-wal") ||
          @guest_schemas.values.any? { |s| s.path == path }
        raise SQLException, "unsupported guest database"
      end
      NativeMemory.memory_schema(@native_id, name, true)
      attached = true
      file = Database.new(path, flags: Constants::Open::READWRITE)
      version = file.get_first_value("PRAGMA data_version")
      raise SQLException, "cannot attach WAL databases" if file.get_first_value("PRAGMA journal_mode") == "wal"
      unless stat.size.zero?
        Database.new(":memory:") do |copy|
          copy_schema(copy, "main", file, "main")
          copy_schema(self, name, copy, "main")
        end
      end
      @guest_schemas[name] = GuestSchema.new(path, file, stat, version, serialize(name))
      complete = true
    ensure
      unless complete
        file&.close
        NativeMemory.memory_schema(@native_id, name, false) if attached
      end
    end

    def detach_guest(name)
      entry = @guest_schemas.fetch(name)
      raise BusyException, "transaction in progress" if transaction_active?
      if serialize(name) != entry.image
        stat = File.stat(entry.path)
        unless File.realpath(entry.path) == entry.path && stat.dev == entry.stat.dev &&
            stat.ino == entry.stat.ino && entry.file.get_first_value("PRAGMA data_version") == entry.version
          raise BusyException, "attached file changed"
        end
        copy_schema(entry.file, "main", self, name)
      end
      NativeMemory.memory_schema(@native_id, name, false)
      @guest_schemas.delete(name)
      entry.file.close
    end
    private :attach_guest, :detach_guest, :copy_schema
    def open16(*)
      raise SQLite3::Exception, "database is already open" if @native_id
      raise SQLite3::Exception, "UTF-16 filenames require a Wasm connection"
    end
    private :open_v2, :open16
  end

  class MemoryBackup < Backup
    def initialize(dst, dst_name, src, src_name)
      dst_name = String.try_convert(dst_name) or raise TypeError, "invalid database name"
      src_name = String.try_convert(src_name) or raise TypeError, "invalid database name"
      raise SQLite3::Exception, "backup is already initialized" if @handle
      raise ArgumentError, "cannot backup from a closed database" if src.closed?
      raise ArgumentError, "cannot backup to a closed database" if dst.closed?
      @handle = MemoryHandles.backup(self, dst.native_id, dst_name, src.native_id, src_name)
      @dst, @src = dst, src
    end

    def step(pages)
      count = Integer.try_convert(pages) or raise TypeError, "expected a page count"
      NativeMemory.backup_step(handle, count)
    end
    def remaining = NativeMemory.backup_remaining(handle)
    def pagecount = NativeMemory.backup_pagecount(handle)
    def finish
      raise SQLite3::Exception, "cannot use a closed backup" unless MemoryHandles.finish(handle)
      @handle = @dst = @src = nil
    end

    private
    def handle
      @handle or raise SQLite3::Exception, "cannot use a closed backup"
    end
  end

  # SQLite cannot share handles across the VM boundary. Stage the image
  # on the Wasm side so file locks and busy callbacks stay in its VFS.
  class StagedBackup < Backup
    def initialize(dst, dst_name, src, src_name)
      raise ArgumentError, "cannot backup from a closed database" if src.closed?
      raise ArgumentError, "cannot backup to a closed database" if dst.closed?
      @stage = Database.new(":memory:", flags: Constants::Open::READWRITE | Constants::Open::CREATE)
      if MemoryDatabase === src
        @stage.deserialize(src.serialize(src_name))
        @backup = Backup.new(dst, dst_name, @stage, "main")
      else
        raise SQLite3::SQLException, "only main can be deserialized" unless "main".casecmp?(dst_name)
        @backup = Backup.new(@stage, "main", src, src_name)
        @target = dst
        dst.__send__(:track_backup, self)
      end
    rescue Exception
      @stage&.close
      raise
    end

    def step(pages)
      backup = handle
      @running = true
      begin
        code = backup.step(pages)
        if @target && !@copied && code == Constants::ErrorCode::DONE
          NativeMemory.deserialize(@target.native_id, @stage.serialize("main"), "main")
          @copied = true
        end
        code
      ensure
        @running = false
      end
    end
    def remaining = handle.remaining
    def pagecount = handle.pagecount
    def running? = @running
    def finish
      handle.finish
      @target&.__send__(:untrack_backup, self)
      @backup = @target = nil
      @stage.close
      @stage = nil
    end

    private
    def handle
      raise SQLite3::Exception, "cannot use a backup while it is running a step" if @running
      @backup or raise SQLite3::Exception, "cannot use a closed backup"
    end
  end
  private_constant :StagedBackup

  class << Backup
    def new(dst, dst_name, src, src_name)
      if self == Backup && (MemoryDatabase === dst || MemoryDatabase === src)
        unless MemoryDatabase === dst && MemoryDatabase === src
          return StagedBackup.new(dst, dst_name, src, src_name)
        end
        return MemoryBackup.new(dst, dst_name, src, src_name)
      end
      super
    end
  end

  module MemoryStatement
    def prepare(db, sql)
      MemoryHandles.check_byte_length(sql) if String === sql
      text = sql.dup.freeze
      @native_id, rest = MemoryHandles.prepare(self, db.native_id, text, db.authorized? && db)
      rest
    rescue SQLite3::SQLException => error
      error.instance_variable_set(:@code, db.errcode)
      error.instance_variable_set(:@sql, text)
      error.instance_variable_set(:@sql_offset, NativeMemory.error_offset(db.native_id))
      raise
    end
    private :prepare
    def close
      MemoryHandles.close_statement(handle)
      @native_id = nil
      self
    end
    def closed? = !@native_id
    def step
      mask = @connection.callback_mask
      frame = @connection.evaluation unless mask.zero?
      row = frame ? NativeMemory.callback_step(handle, frame, mask) : NativeMemory.step(handle)
      row&.map! do |item|
        item = frame.unwrap(item) if frame
        if String === item && item.encoding == Encoding::UTF_8 && Encoding.default_internal
          item = item.encode(Encoding.default_internal)
        end
        item.freeze
      end&.freeze
    rescue SQLite3::Exception => error
      error.instance_variable_set(:@code, @connection.errcode) unless @connection.closed? || error.code
      raise
    ensure
      frame&.clear
    end
    def done? = NativeMemory.done_p(handle)
    def reset!
      NativeMemory.reset_bang(handle)
      self
    end
    def clear_bindings!
      NativeMemory.clear_bindings_bang(handle)
      self
    end
    def bind_param(key, value)
      key = ":" + key.to_s.delete_prefix(":") if Symbol === key || String === key
      if String === value
        MemoryHandles.check_byte_length(value)
        value = value.b if SQLite3::Blob === value
        unless value.encoding == Encoding::BINARY || value.encoding == Encoding::UTF_8 ||
               (value.ascii_only? && GrubyExtension.respond_to?(:__native_scalar) && Integer === key)
          value = value.encode(Encoding::UTF_8)
          MemoryHandles.check_byte_length(value)
        end
      end
      value = value.to_f if Integer === value && value.bit_length > 63
      NativeMemory.bind(handle, key, value)
      self
    end
    def sql = NativeMemory.get_sql(handle).freeze
    def expanded_sql = NativeMemory.expanded_sql(handle).freeze
    def named_params = NativeMemory.named_params(handle).each(&:freeze).freeze
    def memused = NativeMemory.memused(handle)
    def database_name(i) = NativeMemory.database_name(handle, i)
    def stats_as_hash = NativeMemory.stats_as_hash(handle)
    def stat_for(key)
      raise TypeError, "non-symbol given" unless Symbol === key
      stats_as_hash.fetch(key) { raise ArgumentError, "unknown key: #{key}" }
    end
    private :stats_as_hash, :stat_for
    def column_count = NativeMemory.column_count(handle)
    def column_name(i)
      name = NativeMemory.column_name(handle, i)
      -name if name
    end
    def column_decltype(i) = NativeMemory.column_decltype(handle, i)
    def column_decltype_downcased(i)
      type = column_decltype(i)
      -type.downcase(:ascii) if type
    end
    def bind_parameter_count = NativeMemory.bind_parameter_count(handle)
    def to_a = map { |row| row }
    def to_a_hash = map { |row| columns.zip(row).to_h.freeze }
    private
    def handle
      raise SQLite3::Exception, "closed statement" if closed?
      @native_id
    end
  end

  # Preserve the Wasm VFS for files and non-default connection options.
  class << Database
    def new(file, options = {}, vfs = nil, &block)
      if defined?(Ractor) && Ractor.respond_to?(:main?) && !Ractor.main? &&
          SQLite3.respond_to?(:ractor_safe?) && !SQLite3.ractor_safe?
        raise Ractor::UnsafeError, "SQLite3 was built without Ractor support"
      end
      if self == Database && file == ":memory:" && !vfs && options.is_a?(Hash) &&
          !options[:strict] &&
          (options.keys - %i[adapter database pool reaping_frequency strict extensions pragmas results_as_hash default_transaction_mode]).empty?
        instance = allocate.extend(MemoryDatabase)
        instance.send(:initialize, file, options, vfs, &block)
        return instance
      end
      super
    end
  end
  class << Statement
    def new(db, sql)
      if self == Statement && MemoryDatabase === db
        instance = allocate.extend(MemoryStatement)
        instance.send(:initialize, db, sql)
        return instance
      end
      super
    end
  end
end
