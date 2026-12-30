require 'active_support'
require 'active_support/message_verifier'
require 'active_support/message_encryptor'
require 'active_support/key_generator'
key = ActiveSupport::KeyGenerator.new("password", iterations: 1000).generate_key("example", 32)
verifier = ActiveSupport::MessageVerifier.new(key)
raise unless verifier.verify(verifier.generate("hello")) == "hello"
enc = ActiveSupport::MessageEncryptor.new(key, cipher: "aes-256-gcm")
raise unless enc.decrypt_and_verify(enc.encrypt_and_sign("rails")) == "rails"
puts "PASS ActiveSupport verifier and encryptor"
