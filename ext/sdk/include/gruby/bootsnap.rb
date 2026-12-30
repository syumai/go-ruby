require "fileutils"

module Bootsnap::LoadPathCache::Native
  def self.scan_dir(path)
    files, dirs = [], []
    begin
      children = Dir.children(path)
    rescue Errno::ENOENT, Errno::ENOTDIR
      return [files, dirs]
    end
    children.each_slice(32) do |slice|
      entries = slice.filter_map do |name|
        next if name.start_with?(".")
        full = File.join(path, name)
        directory = File.directory?(full)
        [name, directory] if directory || File.file?(full)
      end
      names, subdirs = __native_scan(entries)
      files.concat(names)
      dirs.concat(subdirs)
    end
    [files, dirs]
  end
end

# Keep compiled objects in this VM. Never deserialize bytecode supplied
# through the guest filesystem, or pass a guest path to the host cache.
module Bootsnap::CompileCache
  module Native
    DIRECT_ISEQ_LOAD = false
    @entries = {}
    @bytes = 0
    class << self
      attr_accessor :readonly, :revalidation

      def compile_option_crc32=(crc)
        raise RangeError unless (0..0xffffffff).cover?(crc)
        release_iseq_buffer if @crc != crc
        @crc = crc
      end

      def release_iseq_buffer
        @entries.clear
        @bytes = 0
      end

      def fetch_iseq(dir, namespace, path, key, compiler, abspath)
        lookup(dir, namespace, path, key, compiler, abspath, :iseq)
      end

      def fetch(dir, namespace, path, key, compiler, args)
        lookup(dir, namespace, path, key, compiler, args, :fetch)
      end

      def precompile(dir, namespace, path, key, compiler)
        return false if readonly
        lookup(dir, namespace, path, key, compiler, nil, :precompile)
      rescue SystemCallError, SyntaxError
        false
      end

      private

      # Mirror Bootsnap's packed cache record in the guest filesystem. Only
      # the VM-local copy may ever reach storage_to_output. Files may have
      # been replaced by another guest and are never trusted as bytecode.
      def persist(file, entry)
        source, stamp, _, storage = entry
        return false if source.bytesize > 65535
        hashes = Bootsnap::LoadPathCache::Native.__native_hashes(Bootsnap::RUBY_CACHE_KEY, @crc, source)
        header = hashes.byteslice(0, 8) + [stamp].pack("Q") + hashes.byteslice(8, 8) +
          [source.bytesize, storage.bytesize].pack("LL")
        FileUtils.mkdir_p(File.dirname(file))
        created = false
        tmp = "#{file}.#{entry.object_id}.tmp"
        File.open(tmp, "wbx", 0o600) do |io|
          created = true
          io.write(header)
          io.write(storage)
        end
        File.rename(tmp, file)
        true
      rescue SystemCallError
        File.unlink(tmp) rescue nil if created
        false
      end

      def lookup(dir, namespace, path, key, compiler, args, mode)
        path = File.path(path)
        file = Bootsnap::LoadPathCache::Native.__native_cache_path(File.expand_path(dir), namespace, File.path(key))
        source = File.binread(path)
        stamp = File.mtime(path).to_i
        id = [file, compiler]
        entry = @entries[id]
        event = entry ? :stale : :miss
        if entry && entry[0].bytesize == source.bytesize
          if entry[1] == stamp && (mode != :iseq || entry[0] == source)
            event = :hit
          elsif revalidation && entry[0] == source
            event = :revalidated
            unless readonly
              entry[1] = stamp
              persist(file, entry)
            end
          end
        end
        if event == :hit || event == :revalidated
          return true if mode == :precompile
          return entry[4] if mode == :iseq && entry[4]
        else
          return compiler.input_to_output(source, path, args) if readonly
          storage = compiler.input_to_storage(source.dup, path)
          if UNCOMPILABLE.equal?(storage)
            return false if mode == :precompile
            return compiler.input_to_output(source, path, args)
          end
          raise TypeError, "expected serialized cache bytes" unless String === storage
          size = source.bytesize + storage.bytesize
          entry = [source, stamp, size, storage.dup.freeze]
          if size <= 262144
            release_iseq_buffer if @entries.size >= 64 || @bytes + size > 1048576
            @bytes -= @entries[id][2] if @entries.key?(id)
            @entries[id] = entry
            @bytes += size
            written = persist(file, entry)
          end
          return !!written if mode == :precompile
        end
        output = compiler.storage_to_output(entry[3].dup, args)
        return compiler.input_to_output(source, path, args) if output.nil? || UNCOMPILABLE.equal?(output)
        entry[4] = output if mode == :iseq
        output
      ensure
        Bootsnap._instrument(event, path) if event && mode != :precompile && Bootsnap.instance_variable_get(:@instrumentation)
      end
    end
  end
end
