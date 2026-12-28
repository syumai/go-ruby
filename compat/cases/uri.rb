require 'uri'

query = URI.encode_www_form(q: 'tea & coffee')
raise 'unexpected result' unless URI.decode_www_form(query) == [['q', 'tea & coffee']]
