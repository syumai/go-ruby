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
        path = File.path(path)
        cached([:iseq, File.expand_path(dir), namespace, key.to_s, File.expand_path(abspath), compiler], path) do
          compiler.input_to_output(nil, path, nil) || RubyVM::InstructionSequence.compile_file(path)
        end
      end

      def fetch(dir, namespace, path, key, compiler, args)
        path = File.path(path)
        source = File.binread(path)
        storage = cached([:storage, File.expand_path(dir), namespace, key.to_s, compiler], path, source) do
          compiler.input_to_storage(source.dup, path)
        end
        unless UNCOMPILABLE.equal?(storage)
          output = compiler.storage_to_output(storage.dup, args)
          return output unless output.nil? || UNCOMPILABLE.equal?(output)
        end
        compiler.input_to_output(source, path, args)
      end

      def precompile(dir, namespace, path, key, compiler)
        return false if readonly
        path = File.path(path)
        if compiler.is_a?(Bootsnap::CompileCache::ISeq::Compiler)
          return !!fetch_iseq(dir, namespace, path, key, compiler, path)
        end
        storage = cached([:storage, File.expand_path(dir), namespace, key.to_s, compiler], path) do |source|
          compiler.input_to_storage(source.dup, path)
        end
        !UNCOMPILABLE.equal?(storage)
      rescue SystemCallError, SyntaxError
        false
      end

      private

      def cached(id, path, source = File.binread(path))
        old = @entries[id]
        stamp = File.mtime(path)
        if old && old[0] == source && (old[1] == stamp || revalidation)
          event = old[1] == stamp ? :hit : :revalidated
          old[1] = stamp unless readonly
          Bootsnap._instrument(event, path) if Bootsnap.instance_variable_get(:@instrumentation)
          return old.last
        end
        Bootsnap._instrument(old ? :stale : :miss, path) if Bootsnap.instance_variable_get(:@instrumentation)
        value = yield source
        return value if readonly || UNCOMPILABLE.equal?(value)
        size = source.bytesize + (value.is_a?(String) ? value.bytesize : 0)
        return value if size > 262144
        release_iseq_buffer if @entries.size >= 64 || @bytes + size > 1048576
        @bytes -= @entries[id][2] if @entries.key?(id)
        @entries[id] = [source, stamp, size, value]
        @bytes += size
        value
      end
    end
  end
end
