require 'loofah'

fragment = Loofah::HTML4::DocumentFragment.parse('<p>one</p><p>two</p>')
raise 'unexpected result' unless fragment.css('p').text == 'onetwo'
