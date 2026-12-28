require 'bcrypt'
raise unless GRUBY_NATIVE_GEMS.fetch("bcrypt") == "3.1.22" && $LOADED_FEATURES.include?("bcrypt_ext.so")

hash = BCrypt::Password.create('tea', cost: 4)
raise 'unexpected result' unless hash == 'tea' && !(hash == 'coffee')
