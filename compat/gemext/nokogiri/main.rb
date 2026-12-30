require "nokogiri"
raise RUBY_PLATFORM unless RUBY_PLATFORM == "wasm32-wasi"
raise unless GRUBY_NATIVE_GEMS.fetch("nokogiri") == "1.20.0"
[Nokogiri::Native.method(:read_memory), Nokogiri::HTML4::EntityLookup.instance_method(:__native_get)].each do |m|
  raise "unexpected method #{m}" unless m.source_location.first.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
end
entities = Nokogiri::HTML4::NamedCharacters
raise unless entities["nbsp"] == 160 && entities.get("amp").name == "amp" && !entities["unknown"]
doc = Nokogiri::XML("<doc><item>豆 &amp; tea</item></doc>")
raise unless doc.text == "豆 & tea" && doc.errors.empty?
raise unless doc.at_xpath("//item").text == doc.text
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
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} nokogiri 1.20.0 readers"
