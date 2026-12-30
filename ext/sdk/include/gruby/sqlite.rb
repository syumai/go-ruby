require "gruby_sqlite3"

module SQLite3
  # Reclaim unreachable handles outside GC. A finalizer must never re-enter
  # the extension while another call is using its frame.
  module MemoryHandles
    @owners = ObjectSpace::WeakMap.new
    @databases = {}
    @statements = {}
    class << self
      def open(owner)
        collect if @databases.size >= 16
        id = NativeMemory.open
        @databases[id] = true
        @owners[id] = owner
        id
      end

      def prepare(owner, db, sql)
        collect if @statements.size >= 64
        id, rest = NativeMemory.prepare(db, sql)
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
        @statements.delete_if { |_, db| id == db }
      end

      private
      def collect
        GC.start
        @statements.keys.each { |id| close_statement(id) unless @owners[id] }
        @databases.keys.each { |id| disconnect(id) unless @owners[id] }
      end
    end
  end
  private_constant :MemoryHandles

  class MemoryDatabase < Database
    attr_reader :native_id
    def open_v2(*)
      @native_id = MemoryHandles.open(self)
    end
    def close
      MemoryHandles.disconnect(@native_id) if @native_id
      @native_id = nil
      self
    end
    def closed? = @native_id.nil?
    def transaction_active? = NativeMemory.transaction_active_p(@native_id)
    def changes = NativeMemory.changes(@native_id)
    def total_changes = NativeMemory.total_changes(@native_id)
    def last_insert_row_id = NativeMemory.last_insert_row_id(@native_id)
    def errmsg = NativeMemory.errmsg(@native_id)
    def errcode = NativeMemory.errcode_(@native_id)
    def serialize(schema = nil)
      NativeMemory.serialize(@native_id, schema)
    end
    def deserialize(data, schema = nil)
      NativeMemory.deserialize(@native_id, String.try_convert(data), schema)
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
    def filename(*) = ""
    private :open_v2
  end

  class MemoryStatement < Statement
    def prepare(db, sql)
      @native_id, rest = MemoryHandles.prepare(self, db.native_id, sql)
      rest
    end
    private :prepare
    def close
      MemoryHandles.close_statement(handle)
      @native_id = nil
      self
    end
    def closed? = !@native_id || @connection.closed?
    def step
      row = NativeMemory.step(handle)
      row&.each { |item| item.freeze }&.freeze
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
        value = value.b if SQLite3::Blob === value
        value = value.encode("UTF-8") unless value.encoding == Encoding::BINARY
      end
      NativeMemory.bind(handle, key, value)
      self
    end
    def sql = NativeMemory.get_sql(handle).freeze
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
    def column_name(i) = -NativeMemory.column_name(handle, i)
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
      if self == Database && file == ":memory:" && !vfs && options.is_a?(Hash) &&
          !options[:strict] && Array(options[:extensions]).empty? &&
          (options.keys - %i[adapter database pool reaping_frequency strict extensions pragmas results_as_hash default_transaction_mode]).empty?
        return MemoryDatabase.new(file, options, vfs, &block)
      end
      super
    end
  end
  class << Statement
    def new(db, sql)
      return MemoryStatement.new(db, sql) if self == Statement && MemoryDatabase === db
      super
    end
  end
end
