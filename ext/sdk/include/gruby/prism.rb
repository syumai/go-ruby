require "prism/prism"

module Prism
  VERSION = "2.3.0"
  BACKEND = :gruby
  %i[parse lex parse_comments parse_lex].each_with_index do |operation, index|
    define_singleton_method(operation) do |source, **options|
      check_option_type(source, String)
      config = serialize_options(options)
      __parse_input(operation, index, String.new(source), config, options.empty?)
    end

    name = operation == :parse_comments ? :parse_file_comments : :"#{operation}_file"
    define_singleton_method(name) do |path, **options|
      path = File.path(path)
      config = serialize_options(options, path)
      __parse_input(operation, index, __read_file(path), config)
    end
  end

  def self.__parse_input(operation, index, input, config, defaults = false, probe: false)
    bytes = if defaults
      index.zero? ? dump(input) : __native_serialize(input, index)
    else
      __native_options(input, index, config.bytes)
    end
    result = Serialize.public_send("load_#{operation}", input, __receive(bytes), config.freeze_result)
    if !probe && config.error_format && (operation == :parse_comments || result.failure?)
      __raise_errors(input, config)
    end
    result
  end
  private_class_method :__parse_input

  def self.__receive(value)
    return value unless Integer === value
    result = String.new(capacity: value, encoding: Encoding::BINARY)
    while (part = __native_next)
      result << part
    end
    raise IOError, "incomplete Prism result" unless result.bytesize == value
    result
  end
  private_class_method :__receive

  def self.__read_file(path)
    check_option_type(path, String)
    File.binread(path)
  rescue Errno::ENOENT
    raise Errno::ENOENT, path
  end
  private_class_method :__read_file

  def self.profile(input, **options)
    check_option_type(input, String)
    config = serialize_options(options)
    __raise_errors(input, config) if config.error_format
    __native_options(input, 8, config.bytes)
  end

  def self.profile_file(path, **options) = profile(__read_file(path), **options, filepath: path)

  # Let libprism decide whether a candidate marker occurs in Ruby code,
  # a heredoc or a comment. Preserve unread data even on non-seekable IO.
  def self.parse_stream(io, **options)
    config = serialize_options(options)
    source = +"".b
    while (line = String.try_convert(io.gets(4090)))
      break if line.empty?
      line = line.byteslice(0, 4095) if line.bytesize > 4095
      source << line.b
      next unless line.b.match?(/__END__(?:\r?\n)?\z/)
      result = __parse_input(:parse, 0, source.dup, config, probe: true)
      break if result.data_loc && result.errors.none? { |e| e.type == :script_not_found }
    end
    __parse_input(:parse, 0, source, config)
  end

  class StringQuery
    %i[local? constant? method_name? keyword?].each_with_index do |operation, index|
      define_singleton_method(operation) do |input, version: nil|
        version = query_version(version)
        case Prism.__native_query(index, input, input.encoding.name, version)
        when -2 then raise ArgumentError, "invalid version: #{version}"
        when -1 then raise ArgumentError, "Invalid or non ascii-compatible encoding"
        when 0 then false
        when 1 then true
        end
      end
    end

    def self.running_version_supported?
      !Prism.send(:version_string_to_number, RUBY_VERSION).nil?
    end
  end

  def self.__raise_errors(input, config)
    format = %i[PM_ERRORS_FORMAT_PLAIN PM_ERRORS_FORMAT_STYLE PM_ERRORS_FORMAT_COLOR].index(config.error_format)
    level, diagnostic = __native_options(input, format + 4, config.bytes)
    if level >= 0
      enc, _, message = __receive(diagnostic).partition("\0")
      klass = [SyntaxError, ArgumentError, LoadError, SystemStackError, Encoding::CompatibilityError].fetch(level)
      error = klass.new(message.force_encoding(level == 2 ? Encoding.find("locale") : enc))
      error.instance_variable_set(:@path, config.filepath) if level.zero?
      raise error
    end
  end

  def self.__with_options(operation, input, options)
    check_option_type(input, String)
    config = serialize_options(options)
    if operation == :dump
      __raise_errors(input, config) if config.error_format
      bytes = __receive(__native_options(input, 0, config.bytes))
      config.freeze_result ? bytes.freeze : bytes
    else
      ok = __native_options(input, 7, config.bytes)
      __raise_errors(input, config) if !ok && config.error_format
      operation == :parse_success? ? ok : !ok
    end
  end
  private_class_method :__raise_errors, :__with_options

  def self.dump_file(path, **options) = dump(__read_file(path), **options, filepath: path)
  def self.parse_file_success?(path, **options) = parse_success?(__read_file(path), **options, filepath: path)
  def self.parse_file_failure?(path, **options) = !parse_file_success?(path, **options)
end
