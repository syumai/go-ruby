require "nokogiri"
raise RUBY_PLATFORM unless RUBY_PLATFORM == "wasm32-wasi"
raise unless GRUBY_NATIVE_GEMS.fetch("nokogiri") == "1.20.0"
[Nokogiri::Native.method(:read_memory), Nokogiri::HTML4::EntityLookup.instance_method(:__native_get)].each do |m|
  raise "unexpected method #{m}" unless m.source_location.first.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
end
raise unless Nokogiri::HTML4::ElementDescription["br"].empty?
raise if Nokogiri::HTML4::ElementDescription["not-an-element"]
raise unless Nokogiri.HTML4("<p>hi</p>").at_xpath("//p").text == "hi"
entities = Nokogiri::HTML4::NamedCharacters
raise unless entities["nbsp"] == 160 && entities.get("amp").name == "amp" && !entities["unknown"]
doc = Nokogiri::XML("<doc><item>豆 &amp; tea</item></doc>")
raise unless doc.text == "豆 & tea" && doc.errors.empty?
raise unless doc.at_xpath("//item").text == doc.text
raise unless Nokogiri::Native.method(:xpath).source_location.first.include?("/gruby_entry_")
catalog = Nokogiri::XML('<books><b id="1">豆</b><b id="2">茶</b></books>')
raise unless catalog.xpath("count(//b)") == 2.0 && catalog.xpath("boolean(//b)")
raise unless catalog.xpath("string(//b[2])") == "茶"
raise unless catalog.xpath("//b/@id").map(&:text) == %w[1 2]
raise unless catalog.at_xpath("//b[last()]")["id"] == "2"
begin
  catalog.xpath("//[")
  raise "invalid XPath accepted"
rescue Nokogiri::XML::SyntaxError
end
raise unless catalog.root.name == "books"
page = Nokogiri::HTML("<p>first<p>second")
raise unless page.css("p").map(&:text) == %w[first second]
2.times do
  begin
    Nokogiri::XML("<broken>", nil, nil, 0)
    raise "expected error"
  rescue Nokogiri::XML::SyntaxError
  end
  raise unless Nokogiri::XML("<ok/>").errors.empty?
end
comment = Nokogiri::XML("<r><!--hello--></r>").at_xpath("//comment()")
raise unless comment.is_a?(Nokogiri::XML::Comment) && comment.to_xml == "<!--hello-->"
namespaced = Nokogiri::XML('<root xmlns:p="urn:sample" p:id="abc"/>')
raise unless namespaced.root.namespace_definitions.first.href == "urn:sample"
attr = namespaced.root.attribute("id")
raise unless attr.value == "abc" && attr.namespace.prefix == "p"
raise unless namespaced.at_xpath("//@*").value == "abc"
reader = Nokogiri::XML::Reader.new("<root><child/></root>")
raise unless reader.map { |r| [r.name, r.depth, r.self_closing?] } ==
  [["root", 0, false], ["child", 1, true], ["root", 0, false]]
raise unless Nokogiri::XML::Reader.new("<r>雪</r>").map(&:value) == [nil, "雪", nil]
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} nokogiri 1.20.0 readers"
