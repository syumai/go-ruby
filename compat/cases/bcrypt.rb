require 'bcrypt'

hash = BCrypt::Password.create('tea', cost: 4)
raise 'unexpected result' unless hash == 'tea' && !(hash == 'coffee')
