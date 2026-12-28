require 'mini_mime'

raise 'unexpected result' unless MiniMime.lookup_by_filename('a.png').content_type == 'image/png'
