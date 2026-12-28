require 'openssl'

raise 'unexpected result' unless OpenSSL::Digest::SHA256.hexdigest('abc') == 'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad'
