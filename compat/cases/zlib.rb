require 'zlib'

raise 'unexpected result' unless Zlib.inflate(Zlib.deflate('tea')) == 'tea'
