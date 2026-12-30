require "prism"
raise unless RUBY_PLATFORM == "wasm32-wasi" && GRUBY_NATIVE_GEMS.fetch("prism") == "2.3.0"
raise unless Prism.method(:__native_serialize).source_location&.first&.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
raise unless Prism.method(:parse_success?).source_location.first.include?("/gruby_entry_")
# A full serialized AST would exceed the SDK frame.
raise unless Prism.parse_success?("x = 1\n" * 4000)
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
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} prism 2.3.0 parser"
