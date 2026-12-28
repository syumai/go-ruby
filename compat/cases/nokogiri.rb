require 'nokogiri'

doc = Nokogiri::HTML('<p class="name">A &amp; B</p>')
raise 'unexpected result' unless doc.at_css('.name').text == 'A & B'
fragment = Nokogiri::HTML4::DocumentFragment.parse('<p>a</p><p>b</p>')
raise 'unexpected result' unless fragment.css('p').text == 'ab'
xml = Nokogiri::XML::DocumentFragment.parse('<entry>one</entry>')
raise 'unexpected result' unless xml.at_xpath('//entry').text == 'one'
