require 'nokogiri'

doc = Nokogiri::HTML('<p class="name">A &amp; B</p>')
raise 'unexpected result' unless doc.at_css('.name').text == 'A & B'
fragment = Nokogiri::HTML4::DocumentFragment.parse('<p>a</p><p>b</p>')
raise 'unexpected result' unless fragment.css('p').text == 'ab'
xml = Nokogiri::XML::DocumentFragment.parse('<entry>one</entry>')
raise 'unexpected result' unless xml.at_xpath('//entry').text == 'one'

tree = Nokogiri::HTML5::DocumentFragment.parse('<div><p>one</p><p>one</p></div>')
edited = tree.dup
edited.css('p').last.content = '<safe> & text'
edited.at_css('div')['class'] = 'book'
edited.at_css('p').replace('<strong>first</strong>')
raise edited.to_html unless edited.to_html == '<div class="book"><strong>first</strong><p>&lt;safe&gt; &amp; text</p></div>'
raise tree.to_html unless tree.css('p').text == 'oneone'
edited.at_css('strong').remove
raise edited.to_html unless edited.text == '<safe> & text'
raise edited.to_xml unless edited.to_xml == edited.to_html
raise edited.content unless edited.content == '<safe> & text'
raise edited.inner_text unless edited.inner_text == edited.content
