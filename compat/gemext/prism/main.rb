require "prism"
raise unless RUBY_PLATFORM == "wasm64-wasi" && GRUBY_NATIVE_GEMS.fetch("prism") == "2.3.0"
raise unless Prism.method(:__native_serialize).source_location&.first&.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
raise unless Prism.method(:parse_success?).source_location.first.include?("/gruby_entry_")
# Raw comment bytes affect regexp encoding, ASCII escape text does not.
{"/a(?#\xE1)b/".b => "Windows-1253", "/a # \xE1\nb/x".b => "Windows-1253",
 "/a(?#\\xE1)b/" => "US-ASCII"}.each do |literal, expected|
  source = "# encoding: Windows-1253\n".b + literal
  [Prism.parse(source, freeze: true), Prism.load(source, Prism.dump(source))].each do |result|
    raise unless result.success? && result.value.statements.body.first.encoding.name == expected
  end
end
# A full serialized AST would exceed the SDK frame.
raise unless Prism.parse_success?("x = 1\n" * 4000)
large = "x = 1\n" * 4000
serialized = Prism.dump(large)
raise unless serialized.bytesize > 65000 && Prism.load(large, serialized).success?
raise unless Prism.parse(large, filepath: "big.rb").success?
%i[dump parse_failure?].each do |op|
  raise unless Prism.method(op).source_location.first.include?("/gruby_entry_")
end
code = "# hello\nclass Book < ApplicationRecord\n  validates :名, presence: true\nend"
ast = Prism.parse(code)
raise ast.errors.inspect unless ast.success?
node = ast.value.statements.body.first
raise unless node.is_a?(Prism::ClassNode) && node.name == :Book
raise unless node.body.body.first.name == :validates
raise unless Prism.parse_comments(code).first.location.slice == "# hello"
raise unless Prism.lex(code).value.any? { |token, _| token.value == "Book" }
raise unless Prism.parse_lex(code).value.first.is_a?(Prism::ProgramNode)
raise unless Prism.load(code, Prism.dump(code)).value.statements.body.first.name == :Book
raise unless Prism.parse_failure?("class Book") && Prism.parse_success?(code)
raise unless Prism.parse("1", freeze: true).value.frozen?
require "stringio"
stream = StringIO.new("42\n__END__\ntrailing")
raise unless Prism.parse_stream(stream).value.statements.body.first.value == 42 && stream.read == "trailing"
raise unless Prism.dump("1", freeze: true).frozen? && Prism.parse_success?("1", filepath: "one.rb")
raise unless Prism.profile("1").nil? && Prism::StringQuery.constant?("Book")
raise if Prism::StringQuery.constant?("book")
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} prism 2.3.0 parser"
