require "nokogiri/version"
raise unless Nokogiri::VERSION_INFO["libxml"]["source"] == "packaged"
require "nokogiri"
raise RUBY_PLATFORM unless RUBY_PLATFORM == "wasm64-wasi"
raise unless GRUBY_NATIVE_GEMS.fetch("nokogiri") == "1.20.0"
raise unless Nokogiri::PACKAGED_LIBRARIES && !Nokogiri::PRECOMPILED_LIBRARIES
raise unless Nokogiri::LIBXML_COMPILED_VERSION == "2.13.9" && Nokogiri::LIBXML_LOADED_VERSION == "21309"
raise unless Nokogiri::LIBXSLT_COMPILED_VERSION == "1.1.43" && Nokogiri::LIBXSLT_LOADED_VERSION == "10143"
raise unless Nokogiri::LIBXML_ICONV_ENABLED && Nokogiri::LIBXML2_PATCHES.length == 6 && Nokogiri::LIBXSLT_PATCHES.length == 1
{"ISO-8859-8-I" => "שלום", "Windows-1258" => "ở"}.each do |encoding, text|
  markup = "<p>#{text}</p>".encode(encoding)
  node = Nokogiri::HTML5(markup, nil, encoding).at_css("p")
  raise unless node.text == text && node.inner_html(encoding: encoding) == text.encode(encoding)
end
raise unless ObjectSpace.memsize_of(nil).zero?
sized = Nokogiri::XML("<root/>")
before_size = ObjectSpace.memsize_of(sized)
sized.root.add_child("<child name='example'>text</child>")
raise unless ObjectSpace.memsize_of(sized) > before_size
raise unless Nokogiri::Native.document_size("<!DOCTYPE r [<!ENTITY x 'ok'>]><r>&x;</r>", false).nil?
[Nokogiri::Native.method(:document_size), Nokogiri::Native.method(:schema_include), Nokogiri::Native.method(:insert_text), Nokogiri::Native.method(:html_charset), Nokogiri::Native.method(:stylesheet), Nokogiri::Native.method(:compare_nodes), Nokogiri::Native.method(:encode_special_chars), Nokogiri::Native.method(:schema_check), Nokogiri::Native.method(:pi_markup), Nokogiri::Native.method(:subset), Nokogiri::Native.method(:read_memory), Nokogiri::Native.method(:sax_parse), Nokogiri::HTML4::EntityLookup.instance_method(:__native_get)].each do |m|
  raise "unexpected method #{m}" unless m.source_location.first.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
end
raise unless Nokogiri.uses_gumbo? && Nokogiri::HTML5::Document != Nokogiri::HTML4::Document
[:html5_document, :html5_output].each do |name|
  raise unless Nokogiri::Native.method(name).source_location.first == Nokogiri::Native.method(:read_memory).source_location.first
end
html5 = Nokogiri.HTML5("<!DOCTYPE html><table><tr><td>x</table><svg><circle /></svg>")
raise unless html5.at_css("table tbody td").text == "x"
raise unless html5.at_css("circle").namespace.href == "http://www.w3.org/2000/svg"
raise unless html5.xpath("//circle").empty? && html5.to_html.include?("<circle></circle>")
raise unless html5.internal_subset.name == "html" && html5.quirks_mode == 0
# HTML names must survive XML snapshots without aliasing a literal marker.
attrs = Nokogiri.HTML5('<p @click="go" :class="hot" gruby-html5-40636c69636b="literal">tea</p>')
para = attrs.at_css('p[\@click]')
raise unless para["@click"] == "go" && para[":class"] == "hot"
raise unless para["gruby-html5-40636c69636b"] == "literal"
para["id"] = "updated"
raise unless attrs.at_css('p[\:class]')["id"] == "updated"
raise unless attrs.to_html.include?('@click="go"') && attrs.to_html.include?('gruby-html5-40636c69636b="literal"')
svg = Nokogiri::HTML5.fragment('<svg xmlns:svg="test"><a xmlns:xlink="http://www.w3.org/1999/xlink" xlink:href="#x"/></svg>')
raise unless svg.at_css("svg").namespace.href == "http://www.w3.org/2000/svg"
raise unless svg.at_css("a")["xmlns:xlink"] == "http://www.w3.org/1999/xlink"
raise unless svg.to_html.include?('xmlns:svg="test"')
literal = Nokogiri.XML('<p gruby-html5-40636c69636b="literal"/>')
raise unless literal.at_xpath("//p")["gruby-html5-40636c69636b"] == "literal"
part = Nokogiri::HTML5.fragment("<p>one<p>two")
raise unless part.css("p").map(&:text) == ["one", "two"]
raise unless Nokogiri::HTML5.fragment("&#0;", max_errors: 1).errors.length == 1
# Reconstructed formatting elements expand a small input past 2 MiB.
value = "abc" * 3000
expanded = "<p><b title=#{value}>" + "<p>x" * 250
[:parse, :fragment].each do |method|
  tree = Nokogiri::HTML5.public_send(method, expanded, max_tree_depth: -1)
  matches = tree.css("b")
  raise unless matches.length == 251 && matches.last["title"] == value
end
begin
  Nokogiri.HTML5("<div>" * 514, max_tree_depth: -1)
  raise "expected tree conversion depth limit"
rescue ArgumentError => error
  raise unless error.message.match?(/depth/i)
end
begin
  oversized = "<p><i title=#{"x" * 25_000}>" + "<p>x" * 5000
  Nokogiri.HTML5(oversized, max_tree_depth: -1)
  raise "expected Gumbo allocation limit"
rescue ArgumentError => error
  raise unless error.message.include?("allocation limit")
end
raise unless Nokogiri.HTML5("<b>ok", max_tree_depth: -1).at_css("b").text == "ok"
recovered = Nokogiri.XML(" \n<?xml version='1.0'?><root/>")
pi, root = recovered.children.to_a
raise unless pi.is_a?(Nokogiri::XML::ProcessingInstruction) && pi.name == "xml" && root.name == "root"
raise unless recovered.xpath("/processing-instruction()").first.equal?(pi)
begin
  Nokogiri::XML::ProcessingInstruction.new(recovered, "xml", "version='1.0'")
  raise "reserved PI target accepted by constructor"
rescue ArgumentError
end
node = recovered.create_element("child", "xmlns:bad!name" => "urn:bad", "xmlns:valid" => "urn:ok")
raise unless node["xmlns:bad!name"] == "urn:bad" && node.namespaces == {"xmlns:valid" => "urn:ok"}
raise if node.to_xml.include?("bad!name")
begin
  Nokogiri::XML::SAX::Parser.new.parse_file("")
  raise "empty path accepted"
rescue Errno::ENOENT
end
raise unless Nokogiri::HTML4::ElementDescription["br"].empty?
raise if Nokogiri::HTML4::ElementDescription["not-an-element"]
raise unless Nokogiri.HTML4("<p>hi</p>").at_xpath("//p").text == "hi"
page = Nokogiri::HTML4('<html><head><meta http-equiv="Content-Type" content="text/html; charset=UTF-8"></head><body>茶</body></html>')
encoded = page.to_html(encoding: "Shift_JIS")
raise unless encoded.encoding == Encoding::Shift_JIS && encoded.encode("UTF-8").include?("茶")
raise unless encoded.include?("charset=Shift_JIS") && page.meta_encoding == "UTF-8"
tree = Nokogiri::XML("<r>left<sep/>right</r>")
before, separator, after = tree.root.children.to_a
tree.root.add_child(before)
raise unless before == after && before.text == "rightleft" && tree.root.children.size == 2
before.content = "merged & escaped"
raise unless after.content == before.content && tree.root.to_xml.include?("merged &amp; escaped")
copy = before.dup
copy.content = "independent"
raise unless copy != before && before.content == "merged & escaped"
separator.add_next_sibling(before)
raise unless tree.root.children.last == after
large = Nokogiri::XML("<r/>")
2.times { large.root.add_child(Nokogiri::XML::Text.new("a" * 40000, large)) }
raise unless large.root.children.size == 1 && large.root.child.content.bytesize == 80000
style = <<~XSL
  <s:stylesheet version="1.0" xmlns:s="http://www.w3.org/1999/XSL/Transform">
    <s:output method="xml" omit-xml-declaration="yes"/>
    <s:param name="label"/>
    <s:template match="/"><out><s:value-of select="$label"/><s:value-of select="/n"/></out></s:template>
  </s:stylesheet>
XSL
transform = Nokogiri.XSLT(style)
input = Nokogiri.XML("<n>7</n>")
result = transform.transform(input, Nokogiri::XSLT.quote_params(label: "豆&"))
raise unless result.root.content == "豆&7"
raise unless transform.serialize(result).strip == "<out>豆&amp;7</out>"
%w[include import].each do |element|
  begin
    Nokogiri.XSLT(style.sub("<s:output", %(<s:#{element} href="unavailable.xsl"/><s:output)))
    raise "accepted external stylesheet"
  rescue RuntimeError => error
    raise unless error.message.include?("external dependency")
  end
end
begin
  Nokogiri.XSLT(style.sub('select="/n"', %q{select="document('file:///unavailable.xml')"})).transform(input)
  raise "accepted external document"
rescue RuntimeError => error
  raise unless error.message.match?(/denied|refused/i)
end
raise unless transform.transform(input).root.content == "7"
handlers = Class.new do
  def select_nodes(set, name)
    set.select { |node| node.name == name }
  end
  def value(nodes)
    nodes.first.content.upcase
  end
  def matches(set, *values)
    values.length == 80 && values.all? { |item| item == set.first.name * 1000 }
  end
  def count_items
    Nokogiri.XML("<r><i/><i/></r>").xpath("//i").length
  end
  def stop
    raise ArgumentError, "guest callback stopped"
  end
end
handler = handlers.new
raise unless input.xpath("nokogiri:count_items()", handler) == 2
large = Array.new(80, "'#{'n' * 1000}'").join(",")
raise unless input.xpath("//n[nokogiri:matches(.,#{large})]", handler).first.equal?(input.root)
context = Nokogiri::XML::XPathContext.new(input)
context.register_variables("num" => "7")
raise unless context.evaluate("/n[.=$num]").first.equal?(input.root)
raise unless input.xpath("nokogiri:select_nodes(//*, 'n')", handler).first.equal?(input.root)
begin
  input.xpath("nokogiri:stop()", handler)
  raise "lost callback exception"
rescue ArgumentError => error
  raise unless error.message == "guest callback stopped"
end
custom = style.sub("<s:stylesheet", '<s:stylesheet xmlns:g="urn:guest"').sub('select="/n"', 'select="g:value(/n)"')
raise unless Nokogiri.XSLT(custom, "urn:guest" => handlers).transform(Nokogiri.XML("<n>tea</n>")).root.text == "TEA"
raise unless input.xpath("nokogiri:value(/n)", handler) == "7"
prologue = Nokogiri.XML("<?app ready?><!DOCTYPE doc><doc/>")
raise unless prologue.children.map(&:name) == %w[app doc doc]
raise unless prologue.children[1].equal?(prologue.internal_subset)
typed = Nokogiri.HTML4("<!DOCTYPE html><p>Hello</p>")
typed.title = "changed"
raise unless typed.children.first.equal?(typed.internal_subset)
raise unless typed.to_html.scan(/<!DOCTYPE/i).size == 1
ordered = Nokogiri.XML("<doc><a/><a/></doc>")
first, last = ordered.xpath("//a").to_a
raise unless (first <=> last) == -1 && (last <=> first) == 1 && (first <=> first) == 0
raise unless (first <=> Nokogiri.XML("<doc/>").root).nil?
raise unless first.encode_special_chars("豆<&") == "豆&lt;&amp;"
raise unless Nokogiri::Slop("<catalog><item>one</item></catalog>").catalog.item.text == "one"
entities = Nokogiri::HTML4::NamedCharacters
raise unless entities["nbsp"] == 160 && entities.get("amp").name == "amp" && !entities["unknown"]
doc = Nokogiri::XML("<doc><item>豆 &amp; tea</item></doc>")
raise unless doc.text == "豆 & tea" && doc.errors.empty?
raise unless doc.at_xpath("//item").text == doc.text
raise unless Nokogiri::Native.method(:xpath).source_location.first.include?("/gruby_entry_")
staff = Nokogiri.XML(<<~XML, &:noent)
  <!DOCTYPE staff SYSTEM "missing.dtd" [
    <!ENTITY city "Dallas">
    <!ENTITY entry "<name>Marie</name>">
  ]>
  <staff city="&city;">&entry;<address>&city;, TX</address></staff>
XML
raise staff.to_xml unless staff.root["city"] == "Dallas" && staff.at_xpath("//name").text == "Marie"
raise unless staff.at_xpath("//address").text == "Dallas, TX"
dtd = staff.internal_subset
raise unless dtd.equal?(staff.root.internal_subset) && dtd.system_id == "missing.dtd"
raise unless dtd.entities["city"].original_content == "Dallas" && staff.external_subset.nil?
model = Nokogiri.XML(<<~XML)
  <!DOCTYPE books [
    <!ELEMENT books (book+)>
    <!ELEMENT book (#PCDATA)>
    <!ATTLIST book lang (en|ja) "ja">
  ]>
  <books><book lang="ja">茶</book></books>
XML
subset = model.internal_subset
raise unless subset.elements["books"].content.name == "book"
raise unless subset.elements["book"].attribute_nodes.first.enumeration == %w[en ja]
raise unless model.validate.empty?
raise unless subset.validate(Nokogiri.XML("<books/>")).first.is_a?(Nokogiri::XML::SyntaxError)
raise unless model.create_entity("city", 1, nil, nil, "東京").content == "東京"
%w[file:///etc/hosts ../staff.dtd https://example.invalid/staff.dtd].each do |url|
  external = Nokogiri.XML(%(<!DOCTYPE r SYSTEM "#{url}"><r/>), &:dtdload)
  raise if external.external_subset
end
[
  '<!ENTITY e SYSTEM "file:///nonexistent">',
  '<!ENTITY child "value"><!ENTITY e "&child;">',
].each do |declarations|
  begin
    Nokogiri.XML("<!DOCTYPE r [#{declarations}]><r>&e;</r>")
    raise "unsupported reference accepted"
  rescue Nokogiri::XML::SyntaxError
  end
end
preserved = Nokogiri.XML('<!DOCTYPE r [<!ENTITY row "one">]><r><item>&row;</item></r>')
preserved.root["id"] = "a"
item = preserved.at_xpath("//item")
raise unless item.child.is_a?(Nokogiri::XML::EntityReference) && item.child.name == "row"
raise unless item.to_xml == "<item>&row;</item>" && item.text == "one"
File.write("/tmp/records.dtd", '<!ELEMENT records ANY><!ELEMENT entry (#PCDATA)><!ENTITY row SYSTEM "row.xml">')
File.write("/tmp/row.xml", '<entry key="a">東京</entry>')
records = '<!DOCTYPE records SYSTEM "records.dtd"><records>&row;</records>'
expanded = Nokogiri.XML(records, "/tmp/data.xml") { |cfg| cfg.dtdload.noent }
raise unless expanded.at_xpath("//entry").text == "東京"
raise unless expanded.external_subset.entities["row"].system_id == "row.xml"
reader = Nokogiri::XML::Reader(records, "/tmp/") { |cfg| cfg.dtdload.noent }
raise unless reader.map(&:value).compact == ["東京"]
unexpanded = Nokogiri::XML::Reader(records, "/tmp/") { |cfg| cfg.dtdload }
raise if unexpanded.map(&:value).compact.include?("東京")
File.write("/tmp/blocked.dtd", '<!ENTITY row SYSTEM "../private.xml">')
begin
  Nokogiri.XML(records.sub("records.dtd", "blocked.dtd"), "/tmp/") { |cfg| cfg.dtdload.noent }
  raise "accepted non-sibling entity"
rescue Nokogiri::XML::SyntaxError
end
blocked = '<!DOCTYPE r [<!ENTITY ext SYSTEM "file:///etc/hosts">]><r>&ext;</r>'
raise unless Nokogiri::XML::Reader(blocked).map(&:value).compact.empty?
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
# Rebind inherited declarations when moving between two prefix scopes.
origin = Nokogiri.XML('<r xmlns:p="urn:old"><p:n><p:leaf/></p:n></r>')
destination = Nokogiri.XML('<r xmlns:p="urn:new" xml:lang="fr"><p:first/></r>')
moved = origin.at_xpath("//p:n")
destination.root.add_child(moved)
raise unless moved.namespace.href == "urn:old" && moved.namespace.document.equal?(destination)
raise unless moved.namespace_definitions == [moved.namespace]
raise unless moved.child.namespace.equal?(moved.namespace) && moved.child.namespace_definitions.empty?
raise unless destination.at_xpath("//old:n", "old" => "urn:old").equal?(moved)
raise unless moved.child.lang == "fr"
raise unless Nokogiri.XML(destination.to_xml).at_xpath("//old:leaf", "old" => "urn:old")
begin
  moved.child.add_child(moved)
  raise "accepted a cycle"
rescue RuntimeError => e
  raise unless e.message.include?("cycle")
end
raise unless destination.root.children.last.equal?(moved)
entity_doc = Nokogiri.XML(<<~XML)
  <?xml version="1.0" encoding="UTF-8"?>
  <!DOCTYPE r [<!ENTITY label "tea">]>
  <r title="a&label;b"/>
XML
raise unless entity_doc.version == "1.0" && entity_doc.encoding == "UTF-8"
pieces = entity_doc.root.attribute("title").children.to_a
entity_doc.root["title"] = "updated"
raise unless pieces.map(&:to_s) == ["a", "&label;", "b"] && pieces.none?(&:parent)
# Both a descendant and an attribute can reference a declaration that
# remove_namespaces! needs to release.
3.times do
  stripped = Nokogiri.XML('<a:r xmlns:a="urn:a" xmlns:b="urn:b"><a:c b:key="tea"/></a:r>')
  raise unless stripped.remove_namespaces!.equal?(stripped)
  raise unless stripped.root.namespaces.empty? && stripped.at_xpath("/r/c")["key"] == "tea"
  raise unless stripped.to_xml(indent: 4).include?("\n    <c ")
  raise unless stripped.root.child.to_html == '<c key="tea"></c>'
end
namespaced = Nokogiri::XML('<root xmlns:p="urn:sample" p:id="abc"/>')
raise unless namespaced.root.namespace_definitions.first.href == "urn:sample"
attr = namespaced.root.attribute("id")
raise unless attr.value == "abc" && attr.namespace.prefix == "p"
raise unless namespaced.at_xpath("//@*").value == "abc"
reader = Nokogiri::XML::Reader.new("<root><child/></root>")
raise unless reader.map { |r| [r.name, r.depth, r.self_closing?] } ==
  [["root", 0, false], ["child", 1, true], ["root", 0, false]]
raise unless Nokogiri::XML::Reader.new("<r>雪</r>").map(&:value) == [nil, "雪", nil]
doc = Nokogiri.XML('<r xmlns:n="urn:book"><n:b id="42"/><b class="one two"/><b>last</b></r>')
node = doc.at_xpath('//x:b[@id=$key]', {"x" => "urn:book"}, {"key" => "42"})
raise unless node.name == "b" && node["id"] == "42"
raise unless doc.at_xpath('//b[nokogiri-builtin:css-class(@class,"two")]').equal?(doc.at_css("b.two"))
raise unless doc.root.at_xpath("./b[last()]").text == "last"
raise unless doc.at_xpath("//b").parent.equal?(doc.root)
cdata = Nokogiri.XML("<r><![CDATA[<x>]]></r>").at_xpath("//text()")
raise unless Nokogiri::XML::CDATA === cdata && cdata.text == "<x>"
built = Nokogiri::XML::Document.new
built.root = built.create_element("r", "A & B", {"id" => 'a"b'})
copy = Nokogiri.XML(built.to_xml)
raise unless copy.text == "A & B" && copy.root["id"] == 'a"b'
reader = Nokogiri::XML::Reader.from_memory('<root xmlns:p="urn:example" id="3"/>')
raise unless reader.depth.zero? && reader.node_type.zero? && reader.attribute_count.zero?
raise unless reader.read && reader.namespaces == {"xmlns:p" => "urn:example"}
raise unless reader.attribute("id") == "3" && reader.attribute_hash == {"id" => "3"}
mutable = +"<r>#{'<x/>' * 200}</r>"
reader = Nokogiri::XML::Reader.from_memory(mutable)
mutable.replace("<broken>")
raise unless reader.source.equal?(mutable) && reader.count == 202
reader = Nokogiri::XML::Reader.from_memory("<root></broken>")
begin
  reader.read
  raise "expected reader error"
rescue Nokogiri::SyntaxError => error
  raise unless reader.errors == [error]
end
fragment = Nokogiri::HTML4.fragment("<div><ul><li>one</li></ul></div><p>two</p>")
raise unless fragment.at_css("li").text == "one" && fragment.at_css("p").text == "two"
xml = '<r xmlns:xi="http://www.w3.org/2001/XInclude"><xi:include href="piece.xml"/></r>'
File.write("/tmp/piece.xml", "<piece>guest</piece>")
plain = Nokogiri.XML(xml, "/tmp/main.xml")
raise if plain.at_xpath("//piece")
included = Nokogiri.XML(xml, "/tmp/main.xml", &:xinclude)
raise included.to_xml unless included.at_xpath("//piece")&.text == "guest"
begin
  Nokogiri.XML(xml, "https://example.invalid/main.xml", &:xinclude)
  raise "unexpected remote include"
rescue Nokogiri::XML::SyntaxError
end
# The pull parser's text limit is per CDATA section, even if a push
# callback only receives a slice of that section.
require "stringio"
cdata_observer = Class.new(Nokogiri::XML::SAX::Document) do
  attr_reader :bytes, :errors
  def initialize
    @bytes = 0
    @errors = []
  end
  def cdata_block(text) = @bytes += text.bytesize
  def error(message) = @errors << message
end
[[10_000_000], [10_000_001], [5_000_100, 5_000_100]].each do |sizes|
  doc = cdata_observer.new
  xml = "<r>" + sizes.map { |size| "<![CDATA[" + "x" * size + "]]>" }.join + "</r>"
  Nokogiri::XML::SAX::Parser.new(doc).parse(StringIO.new(xml))
  if sizes.max > 10_000_000
    raise unless doc.errors.first&.include?("CData section too big") && doc.bytes <= 10_000_000
  else
    raise unless doc.errors.empty? && doc.bytes == sizes.sum
  end
end

handler = Class.new(Nokogiri::XML::SAX::Document) do
  attr_reader :tags, :text
  def initialize
    @tags = []
    @text = +""
  end

  def start_element_namespace(name, attrs, prefix, uri, ns)
    @tags << [name, attrs.map(&:value), prefix, uri]
  end

  def characters(chunk)
    @text << chunk
  end
end
left, right = Array.new(2) { Nokogiri::XML::SAX::PushParser.new(handler.new) }
left << '<a:x xmlns:a="urn:a" id="one">'
right << "<y>other"
left << "first</a:x>"
right << "</y>"
right.finish
left.finish
raise unless left.document.tags == [["x", ["one"], "a", "urn:a"]]
raise unless left.document.text == "first" && right.document.text == "other"
many = handler.new
Nokogiri::XML::SAX::Parser.new(many).parse_memory("<r>" + ("<i>" + "x" * 160 + "</i>") * 500 + "</r>")
raise unless many.tags.size == 501 && many.text.size == 80000
nested = '<!DOCTYPE r [<!ENTITY a "hello"><!ENTITY b "&a;">]><r>before&b;after</r>'
recovered = Nokogiri.XML(nested, &:noent)
raise unless recovered.root.text == "beforeafter" && !recovered.errors.empty?
begin
  Nokogiri.XML(nested) { |cfg| cfg.strict.noent }
  raise "strict parsing accepted unsupported expansion"
rescue Nokogiri::XML::SyntaxError
end
payload = "雪" * 200_000
large_entity = %Q{<!DOCTYPE r [<!ENTITY label "tea"><!ENTITY e "#{payload}">]><r id="&label;">&e;</r>}
raise unless Nokogiri.XML(large_entity, &:noent).root.text == payload
large_sax = handler.new
Nokogiri::XML::SAX::Parser.new(large_sax).parse_memory(large_entity) { |ctx| ctx.replace_entities = true }
raise unless large_sax.text == payload && large_sax.text.valid_encoding?
raise unless large_sax.tags.first[1] == ["tea"]
external = handler.new
Nokogiri::XML::SAX::Parser.new(external).parse_memory(
  '<!DOCTYPE r [<!ENTITY ext SYSTEM "file:///etc/hosts">]><r>&ext;</r>'
) { |ctx| ctx.replace_entities = true }
raise unless external.text.empty?
File.write("/tmp/guest-entity.txt", "雪" * 30000)
entity_input = '<!DOCTYPE r [<!ENTITY value SYSTEM "/tmp/guest-entity.txt">]><r>&value;</r>'
plain = handler.new
Nokogiri::XML::SAX::Parser.new(plain).parse_memory(entity_input)
raise "external entity expanded by default" unless plain.text.empty?
push = Nokogiri::XML::SAX::PushParser.new(handler.new)
push.replace_entities = true
push << entity_input.byteslice(0, 39)
push << entity_input.byteslice(39..)
push.finish
raise "split SYSTEM declaration" unless push.document.text == "雪" * 30000
File.write("/tmp/guest-entity.txt", "x" * 1_048_577)
begin
  Nokogiri::XML::SAX::Parser.new(handler.new).parse_memory(entity_input) { |ctx| ctx.replace_entities = true }
  raise "oversized external entity"
rescue Nokogiri::XML::SyntaxError => e
  raise unless e.message.include?("resource limit")
ensure
  File.unlink("/tmp/guest-entity.txt")
end
schema_doc = Nokogiri::XML(<<~XML)
  <xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema">
    <xs:element name="count" type="xs:integer"/>
  </xs:schema><?keep value?><!--after-->
XML
schema = Nokogiri::XML::Schema.from_document(schema_doc)
raise unless schema_doc.root.next_sibling.name == "keep" && schema_doc.children.last.comment?
good = Nokogiri::XML("<count>42</count>")
bad = Nokogiri::XML("<count>oops</count>")
raise unless schema.valid?(good)
File.write("/tmp/child.xsd", '<s:schema xmlns:s="http://www.w3.org/2001/XMLSchema" xmlns:t="http://www.w3.org/2001/XMLSchema"><s:element name="count" type="t:integer"/></s:schema>')
includer = Nokogiri::XML('<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema"><xs:include schemaLocation="child.xsd"/></xs:schema>', "/tmp/main.xsd")
included_schema = Nokogiri::XML::Schema.from_document(includer)
File.unlink("/tmp/child.xsd")
raise "schema snapshot" unless included_schema.valid?(good) && !included_schema.valid?(bad)
raise "mutated schema" unless includer.root.element_children.first.name == "include"
# Imports retain their own target namespace. The guest snapshot survives
# removal of the XSD, and a document must satisfy the imported type.
File.write("/tmp/types.xsd", <<~XML)
  <!DOCTYPE schema SYSTEM "https://example.invalid/schema.dtd" [<!ENTITY label "local">]>
  <schema xmlns="http://www.w3.org/2001/XMLSchema" targetNamespace="urn:types">
    <simpleType name="number"><restriction base="integer"/></simpleType>
  </schema>
XML
importer = <<~XML
  <xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:t="urn:types">
    <xs:import namespace="urn:types" schemaLocation="types.xsd"/>
    <xs:element name="count" type="t:number"/>
  </xs:schema>
XML
load_schema = ->(name) do
  doc = Nokogiri::XML(importer.sub("types.xsd", name), "/tmp/parent.xsd")
  Nokogiri::XML::Schema.from_document(doc)
end
imported = load_schema.call("types.xsd")
File.symlink("types.xsd", "/tmp/link.xsd")
%w[link.xsd ../tmp/types.xsd /tmp/types.xsd file:///tmp/types.xsd https://example.invalid/s.xsd].each do |name|
  begin
    load_schema.call(name)
    raise "accepted external schema import #{name}"
  rescue Nokogiri::XML::SyntaxError
  end
end
File.unlink("/tmp/link.xsd", "/tmp/types.xsd")
raise "imported schema snapshot" unless imported.valid?(good) && !imported.valid?(bad)
issues = schema.validate(bad)
raise unless issues.size == 1 && issues.first.path == "/count" && issues.first.error?
raise unless schema.errors.empty? && schema.valid?(good)
File.write("/tmp/instance.xml", bad.to_xml)
raise unless schema.validate("/tmp/instance.xml").first.path.nil?
rng = Nokogiri::XML::RelaxNG('<element xmlns="http://relaxng.org/ns/structure/1.0" name="entry"><empty/></element>')
raise unless rng.valid?(Nokogiri::XML("<entry/>")) && !rng.valid?(good)
begin
  Nokogiri::XML::Schema('<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema"><xs:include schemaLocation="file:///etc/hosts"/></xs:schema>')
  raise "accepted external XSD"
rescue Nokogiri::XML::SyntaxError => error
  raise unless error.message.include?("external schema")
end
begin
  Nokogiri::XML::RelaxNG('<externalRef xmlns="http://relaxng.org/ns/structure/1.0" href="https://example.invalid/schema"/>')
  raise "accepted external RNG"
rescue Nokogiri::XML::SyntaxError => error
  raise unless error.message.include?("external schema")
end
tree = Nokogiri.XML('<r xmlns:p="urn:p" id="a" p:id="b"><x/>text<y/></r>')
root = tree.root
raise unless root.attribute_with_ns("id", "urn:p").value == "b"
raise unless root["id"] == "a" && root["p:id"] == "b"
raise unless root.at_xpath("x").next_element.name == "y"
raise unless root.at_xpath("y").previous_element.name == "x"
reader = Nokogiri::XML::Reader.from_memory("<r><a/></r>")
raise unless reader.read && reader.outer_xml == "<r><a/></r>" && reader.inner_xml == "<a/>"
raise unless reader.read && reader.name == "a"
moving = Nokogiri.XML("<r><src><x/></src><dst><y/></dst></r>")
moving.at_xpath("//y").add_previous_sibling(moving.at_xpath("//x"))
raise unless moving.xpath("//dst/*").map(&:name) == %w[x y]
raise unless moving.xpath("//src/*").empty?
scoped = Nokogiri.XML('<r xmlns:p="urn:p"><p:a id="x"/></r>')
raise unless scoped.at_xpath("/").equal?(scoped)
raise unless scoped.at_xpath("//p:a[@id=$id]", nil, id: "x").namespace.href == "urn:p"
raise unless scoped.xpath("//p:a", "p" => "urn:other").empty?
raise unless scoped.at_css("p|a").namespaces["xmlns:p"] == "urn:p"
binding = scoped.root.xpath("namespace::*").find { |ns| ns.prefix == "p" }
raise unless binding.href == "urn:p" && binding.document.equal?(scoped)
source = Nokogiri.XML("<r><a>one</a><a>two</a></r>")
target = Nokogiri.XML('<r xmlns="urn:dest"/>')
source.xpath("//a").each { |node| target.root.add_child(node) }
raise unless target.root.children.map { |child| child.namespace.href } == ["urn:dest"] * 2
raise unless target.xpath("//xmlns:a").map(&:text) == %w[one two]
raise unless source.xpath("//a").empty?
slice = target.xpath("//xmlns:a")[0..0]
raise unless slice.document.equal?(target) && slice.first.text == "one"
require "stringio"
html_io = StringIO.new('<html><head><meta charset="UTF-8"><title>Tea</title></head></html>'.b)
html_doc = Nokogiri.HTML4(html_io)
raise unless html_doc.meta_encoding == "UTF-8" && html_doc.title == "Tea"
canonical = Nokogiri.XML('<r xmlns:p="urn:p"><p:a z="2" a="1"/><!--x--></r>')
raise unless canonical.canonicalize == '<r xmlns:p="urn:p"><p:a a="1" z="2"></p:a></r>'
raise unless canonical.canonicalize(nil, nil, true).include?("<!--x-->")
raise unless canonical.at_xpath("//p:a").canonicalize == '<p:a xmlns:p="urn:p" a="1" z="2"></p:a>'
raise unless canonical.canonicalize { false }.empty?
raise unless Nokogiri.method(:HTML) == Nokogiri.method(:HTML4)
raise unless Nokogiri.method(:make).source_location.first.end_with?("/nokogiri.rb")
frag = Nokogiri::XML.fragment('<a/><p class="article">one</p><p>two</p>')
raise unless frag.at_css("p").equal?(frag.children[1])
copy = frag.dup
copy.at_css("p").unlink
raise unless frag.search(".//a", "p.article").length == 2 && copy.css("p").map(&:content) == ["two"]

defaults = Nokogiri.XML('<!DOCTYPE r [<!ATTLIST i a CDATA "x">]><r><i a="owned"/><i/></r>', &:dtdattr)
raise unless defaults.xpath("//i").map { |node| node["a"] } == ["owned", "x"]

scoped = Nokogiri.XML('<r xmlns:q="urn:q"><branch><q:leaf/></branch></r>')
branch = scoped.at_xpath("//branch").unlink
raise unless branch.at_xpath("./q:leaf", "q" => "urn:q").namespace.href == "urn:q"
fallback = Nokogiri.XML(<<~XML)
  <r xmlns:xi="http://www.w3.org/2001/XInclude" xmlns:q="urn:q">
    <xi:include href="absent.xml"><xi:fallback><q:leaf/></xi:fallback></xi:include>
  </r>
XML
fallback.do_xinclude
raise unless fallback.at_xpath("//q:leaf", "q" => "urn:q").namespace.href == "urn:q"

wide = '<?xml version="1.0" encoding="UTF-16"?><r>猫</r>'.encode("UTF-16")
encoded = Nokogiri.XML(wide).to_xml
raise unless encoded.encoding == Encoding::UTF_16 && Nokogiri.XML(encoded).root.text == "猫"
problem = Nokogiri.XML("invalid").errors.first
raise unless problem.fatal? && problem.line == 1 && problem.column > 0

ids = (0...161).map(&:to_s)
paged = "<r>" + ids.map { |id| "<n>#{id}</n>" }.join + "</r>"
raise unless Nokogiri.XML(paged).xpath("//n").map(&:content) == ids
token, rows = Nokogiri::Native.xpath(false, paged, ["//n", nil, [], []])
raise unless Integer === token && rows.size < ids.size
Nokogiri.XML("<root/>").xpath("/*")
begin
  Nokogiri::Native.xpath_next(token, paged)
  raise "reused an expired XPath result"
rescue ArgumentError
end

page = Nokogiri.HTML4("<html><body>" + ("<p>" + "abc" * 1000 + "</p>") * 25 + "<br></body></html>")
raise unless page.to_xhtml.include?("<br />") && page.to_xhtml.bytesize > 65536
raise unless page.xpath("nokogiri:count_items()", handlers.new) == 2

large = Nokogiri::HTML4("<p>" + "x" * 70000 + "</p>")
raise unless large.text.size == 70000

# Check real response bytes as well as the upstream connection counter.
if Process.respond_to?(:fork) && defined?(GuestProcess::ForkJob)
  def serve_xml(body)
    server = TCPServer.new("127.0.0.1",0)
    port = server.addr[1]
    pid = Process.fork do
      sock = server.accept
      raise unless sock.gets.start_with?("GET /resource ")
      sock.write("HTTP/1.0 200 OK\r\n\r\n" + body)
      sock.close
    end
    server.close
    yield "http://127.0.0.1:#{port}/resource"
    raise unless Process.wait2(pid).last.success?
  end
  serve_xml("<foo>included</foo>") do |url|
    doc = Nokogiri::XML(%Q[<doc xmlns:xi="http://www.w3.org/2001/XInclude"><xi:include href="#{url}"/></doc>])
    doc.do_xinclude { |c| c.nononet }
    raise unless doc.at_xpath("//foo").text == "included"
  end
  serve_xml('<schema xmlns="http://www.w3.org/2001/XMLSchema" targetNamespace="urn:t"><simpleType name="number"><restriction base="integer"/></simpleType></schema>') do |url|
    schema = Nokogiri::XML::Schema.new(%Q[<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:t="urn:t"><xs:import namespace="urn:t" schemaLocation="#{url}"/><xs:element name="count" type="t:number"/></xs:schema>], Nokogiri::XML::ParseOptions.new.nononet)
    raise unless schema.valid?(Nokogiri::XML("<count>1</count>")) && !schema.valid?(Nokogiri::XML("<count>bad</count>"))
  end
end

puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} nokogiri 1.20.0 readers"
