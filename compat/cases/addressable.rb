require 'addressable/uri'

raise 'unexpected result' unless Addressable::URI.parse('https://example.org/a b').normalize.path == '/a%20b'
