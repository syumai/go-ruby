require 'public_suffix'

raise 'unexpected result' unless PublicSuffix.domain('shop.example.co.uk') == 'example.co.uk'
