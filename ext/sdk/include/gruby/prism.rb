require "prism/prism"

module Prism
  VERSION = "2.3.0"
  BACKEND = :gruby
  %i[parse lex parse_comments parse_lex].each_with_index do |operation, index|
    define_singleton_method(operation) do |source, **options|
      check_option_type(source, String)
      input = String.new(source)
      config = serialize_options(options)
      bytes = if options.empty?
        index.zero? ? dump(input) : __native_serialize(input, index)
      else
        __native_options(input, index, config.bytes)
      end
      result = Serialize.public_send("load_#{operation}", input, bytes, config.freeze_result)
      if config.error_format && (operation == :parse_comments || result.failure?)
        format = %i[PM_ERRORS_FORMAT_PLAIN PM_ERRORS_FORMAT_STYLE PM_ERRORS_FORMAT_COLOR].index(config.error_format)
        level, diagnostic = __native_options(input, format + 4, config.bytes)
        if level >= 0
          enc, _, message = diagnostic.partition("\0")
          klass = [SyntaxError, ArgumentError, LoadError, SystemStackError, Encoding::CompatibilityError].fetch(level)
          error = klass.new(message.force_encoding(level == 2 ? Encoding.find("locale") : enc))
          error.instance_variable_set(:@path, config.filepath) if level.zero?
          raise error
        end
      end
      result
    end
    name = operation.to_s.sub(/\A(parse|lex)/) { |prefix| "#{prefix}_file" }
    define_singleton_method(name) do |path, **options|
      public_send(operation, File.binread(path), **options, filepath: path)
    end
  end
  def self.parse_file_success?(path) = parse_success?(File.binread(path))
  def self.parse_file_failure?(path) = !parse_file_success?(path)
end
