require "gruby_prism"

module Prism
  VERSION = "2.3.0"
  BACKEND = :gruby
  def self.dump(source)
    __native_serialize(source, 0)
  end
  %i[parse lex parse_comments parse_lex].each_with_index do |operation, index|
    define_singleton_method(operation) do |source, freeze: false|
      input = source.dup
      Serialize.public_send("load_#{operation}", input, __native_serialize(input, index), freeze)
    end
    name = operation.to_s.sub(/\A(parse|lex)/) { |prefix| "#{prefix}_file" }
    define_singleton_method(name) do |path, **options|
      public_send(operation, File.binread(path), **options)
    end
  end
  def self.parse_failure?(source) = !parse_success?(source)
  def self.parse_file_success?(path) = parse_success?(File.binread(path))
  def self.parse_file_failure?(path) = !parse_file_success?(path)
end
