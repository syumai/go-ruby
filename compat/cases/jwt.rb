require 'jwt'

key = 'x' * 32
token = JWT.encode({'sub' => '42'}, key, 'HS256')
raise 'unexpected result' unless JWT.decode(token, key, true, algorithm: 'HS256').first['sub'] == '42'
