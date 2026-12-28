require 'marcel'

raise 'unexpected result' unless Marcel::MimeType.for(name: 'test.png') == 'image/png'
