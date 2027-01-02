$LOAD_PATH.unshift(*Dir["/vendor/*/lib"]) if Dir.exist?("/vendor")
require "rbs"
raise unless RUBY_PLATFORM == "wasm64-wasi" && GRUBY_NATIVE_GEMS.fetch("rbs") == "4.4.1"
raise unless RBS.method(:__native_parse).source_location&.first&.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
raise unless RBS::Repository.default.gems.key?("date")
raise unless File.file?(File.join(RBS::EnvironmentLoader::DEFAULT_CORE_ROOT, "array.rbs"))
raise unless RBS.method(:__native_read).source_location.first.include?("/gruby_entry_")
large_signature = (1..500).map { |i| "class Book#{i}\n  def name: () -> String\nend\n" }.join
large_decls = RBS::Parser.parse_signature(large_signature).last
raise unless large_decls.size == 500 && large_decls.last.name.to_s == "Book500"
signature = "class Book\n  def title: () -> String\nend"
raise unless RBS.method(:__native_signature).source_location.first.include?("/gruby_entry_")
size = RBS.__native_signature(signature, 0, signature.bytesize)
raise unless size && RBS.__native_read.bytesize == size
_, _, declarations = RBS::Parser.parse_signature(signature)
book = declarations.fetch(0)
raise unless book.name.to_s == "Book" && book.members.first.name == :title
raise unless book.location.source == signature
raise unless RBS::Parser.parse_type("Array[String]").to_s == "Array[String]"
raise unless RBS::Parser.parse_type("A", variables: [:A]).is_a?(RBS::Types::Variable)
raise unless RBS::Parser.parse_method_type("(String) -> bool").to_s == "(String) -> bool"
raise unless RBS::Parser.lex(signature).value.first.location.source == "class"
begin
  RBS::Parser.parse_signature("class Book")
  raise "invalid signature accepted"
rescue RBS::ParsingError
end
buffer = RBS::Buffer.new(content: "(String, ...) -> void", name: "forwarding.rbs")
bytes = RBS::Parser._parse_method_type_to_bytes(buffer, 0, buffer.content.bytesize, nil, true, true)
raise unless RBS::WASM::Deserializer.deserialize(bytes, buffer).type.forwarding?
begin
  RBS::Parser.parse_method_type(buffer)
  raise "forwarding leaked into default parser"
rescue RBS::ParsingError
end
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} rbs 4.4.1 parser"
