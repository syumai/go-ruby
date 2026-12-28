require 'builder'

raise 'unexpected result' unless Builder::XmlMarkup.new.title('A&B') == '<title>A&amp;B</title>'
