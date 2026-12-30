require "prism/prism"

module Prism
  VERSION = "2.3.0"
  BACKEND = :gruby
  %i[parse lex parse_comments parse_lex].each_with_index do |operation, index|
    define_singleton_method(operation) do |source, freeze: false|
      input = source.dup
      bytes = index.zero? ? dump(input) : __native_serialize(input, index)
      Serialize.public_send("load_#{operation}", input, bytes, freeze)
    end
    name = operation.to_s.sub(/\A(parse|lex)/) { |prefix| "#{prefix}_file" }
    define_singleton_method(name) do |path, **options|
      public_send(operation, File.binread(path), **options)
    end
  end
  def self.parse_file_success?(path) = parse_success?(File.binread(path))
  def self.parse_file_failure?(path) = !parse_file_success?(path)
end
