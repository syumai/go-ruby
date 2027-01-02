require "openssl"
raise RUBY_PLATFORM unless RUBY_PLATFORM == "wasm64-wasi"
raise unless GRUBY_NATIVE_GEMS.fetch("openssl") == "4.1.0"
raise unless OpenSSL.errors == [] && [true, false].include?(OpenSSL.fips_mode)
raise unless OpenSSL::Cipher.ciphers.include?("aes-128-gcm")
[OpenSSL.method(:__tls_defaults), OpenSSL.method(:__tls), OpenSSL.method(:errors), OpenSSL.method(:fips_mode),
 OpenSSL.method(:fips_mode=), OpenSSL.method(:fixed_length_secure_compare), OpenSSL::Random.method(:random_bytes),
 OpenSSL::KDF.method(:__native_pbkdf2_hmac), OpenSSL::KDF.method(:__native_hkdf),
 OpenSSL::HMAC.method(:__native_digest), OpenSSL::PKey.method(:__native_read)].each do |m|
  raise "unexpected method #{m}" unless m.source_location.first.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
end
raise unless OpenSSL::OpenSSLError.new("manual").errors.nil?
begin
  OpenSSL::X509::Certificate.new("invalid DER")
  raise "accepted invalid certificate"
rescue OpenSSL::X509::CertificateError => error
  raise unless error.errors.any? && error.errors.all? { |entry| entry.start_with?("error:") }
  raise unless OpenSSL.errors.empty?
end
mode = OpenSSL.fips_mode
2.times { raise unless OpenSSL.public_send(:fips_mode=, mode) == mode }
begin
  OpenSSL.fips_mode = !mode
  raise "guest changed host FIPS mode"
rescue OpenSSL::OpenSSLError
  raise unless OpenSSL.fips_mode == mode
end
raise unless OpenSSL::Digest.digests.include?("sha256")
digest = OpenSSL::Digest.new("SHA256") << "abc"
raise unless digest.dup.hexdigest == OpenSSL::Digest::SHA256.hexdigest("abc")
if OpenSSL::OPENSSL_VERSION_NUMBER >= 0x30300000
  shake = OpenSSL::Digest.new("SHAKE128") << "abc"
  raise unless shake.dup.squeeze(16) == shake.squeeze(5) + shake.squeeze(11)
end
if OpenSSL::KDF.respond_to?(:scrypt)
  raw = OpenSSL::KDF.method(:__native_scrypt)
  raise unless raw.source_location.first.include?("/gruby_entry_")
  begin
    raw.call("test", salt: "salt", N: 1 << 20, r: 8, p: 1, length: 32)
    raise "excessive work factor accepted"
  rescue ArgumentError => error
    raise unless error.message.include?("outside SDK limits")
  end
end
count = Object.new
def count.to_int = 23
raise unless OpenSSL::Random.random_bytes(count).bytesize == 23
first = +"before"
second = Object.new
second.define_singleton_method(:to_str) do
  first.replace("x" * 100_000)
  "x" * 100_000
end
raise "borrowed before coercion" unless OpenSSL.fixed_length_secure_compare(first, second)
begin
  OpenSSL.fixed_length_secure_compare("only", Object.new)
  raise "missing to_str"
rescue TypeError
end
raise unless OpenSSL::Random.random_bytes(31).bytesize == 31
raise unless OpenSSL.fixed_length_secure_compare("abc", "abc")
raise if OpenSSL.fixed_length_secure_compare("abc", "abd")
begin
  OpenSSL.fixed_length_secure_compare("abc", "")
  raise "expected length error"
rescue ArgumentError
end
raise unless OpenSSL::PKCS5.pbkdf2_hmac("password","salt",1,32,OpenSSL::Digest::SHA256.new).unpack1("H*") ==
  "120fb6cffcf8b32c43e7225256c4f837a86548c92ccc35480805987cb70be17b"
key = OpenSSL::KDF.hkdf("\x0b"*22, salt: (0..12).to_a.pack("C*"), info: (240..249).to_a.pack("C*"), length: 42, hash: "SHA256")
raise unless key.unpack1("H*") == "3cb25f25faacd57a90434f64d0362f2a2d2d0a90cf1a5a4c5db02d56ecc4c5bf34007208d5b887185865"
raise unless OpenSSL::HMAC.hexdigest("SHA256", "key", "data") ==
  "5031fe3d989c6d1537a013fa6e739da23463fdaec3b70137d828e36ace221bd0"
raise unless OpenSSL::HMAC.digest(OpenSSL::Digest::SHA1.new, "a", "b").bytesize == 20
raise unless OpenSSL::Cipher.method(:__native_crypt).source_location.first.include?("gruby_entry_")
%w[ccm ocb].each do |mode|
  [128, 192, 256].each do |bits|
    name = "aes-#{bits}-#{mode}"
    next unless OpenSSL::Cipher.ciphers.include?(name)
    key = OpenSSL::Random.random_bytes(bits / 8)
    nonce = OpenSSL::Random.random_bytes(12)
    input = "guest\0payload".b * 3
    setup = proc do |direction|
      cipher = OpenSSL::Cipher.new(name).public_send(direction)
      cipher.auth_tag_len = 16
      cipher.iv_len = nonce.bytesize
      cipher.key, cipher.iv = key, nonce
      cipher.ccm_data_len = input.bytesize if mode == "ccm"
      cipher.auth_data = "header"
      cipher
    end
    enc = setup.call(:encrypt)
    encrypted = enc.update(input) + enc.final
    tag = enc.auth_tag
    raise name unless tag.bytesize == 16
    dec = setup.call(:decrypt)
    dec.auth_tag = tag
    raise name unless dec.update(encrypted) + dec.final == input
    bad = setup.call(:decrypt)
    bad.auth_tag = tag.dup.tap { |t| t.setbyte(0, t.getbyte(0) ^ 1) }
    buffer = +""
    begin
      bad.update(encrypted, buffer)
      raise "unverified output" unless buffer.empty?
      bad.final
      raise "accepted invalid tag for #{name}"
    rescue OpenSSL::Cipher::CipherError
      raise "unverified output" unless buffer.empty?
    end
    if mode == "ccm"
      wrong_size = setup.call(:decrypt)
      wrong_size.auth_tag = tag
      wrong_size.ccm_data_len = input.bytesize + 1
      begin
        wrong_size.update(encrypted)
        raise "accepted mismatched CCM length"
      rescue OpenSSL::Cipher::CipherError
      end
    end
  end
end
%w[aes-128-gcm aes-192-gcm aes-256-gcm aes-128-cbc aes-192-cbc aes-256-cbc aes-128-ctr aes-192-ctr aes-256-ctr].each do |name|
  cipher = OpenSSL::Cipher.new(name)
  key = OpenSSL::Random.random_bytes(cipher.key_len)
  cipher.encrypt
  cipher.key = key
  iv = cipher.random_iv
  if cipher.authenticated?
    cipher.auth_data = "context"
  else
    begin
      cipher.auth_data = "unexpected"
      raise "non-AEAD cipher accepted authentication data"
    rescue OpenSSL::Cipher::CipherError
    end
  end
  encrypted = cipher.update("sample") + cipher.final
  if cipher.authenticated?
    tag = cipher.auth_tag
    raise "GCM requires a full tag" unless tag.bytesize == 16 && cipher.auth_tag(16) == tag
    cipher.decrypt
    cipher.key = key
    cipher.iv = iv
    supplied = tag.dup
    wrapper = Object.new
    wrapper.define_singleton_method(:to_str) { supplied }
    raise "auth_tag= conversion" unless cipher.send(:auth_tag=, wrapper).equal?(supplied)
    supplied.clear
    cipher.auth_data = "context"
    raise "auth_tag= retained caller buffer" unless cipher.update(encrypted) + cipher.final == "sample"
  end
  decode = lambda do |aad|
    cipher.decrypt
    cipher.key = key
    cipher.iv = iv
    cipher.auth_tag = tag if tag
    cipher.auth_data = aad if tag
    cipher.update(encrypted) + cipher.final
  end
  raise name unless decode.call("context") == "sample"
  next unless tag
  cipher.decrypt
  cipher.key = key
  cipher.iv = iv
  cipher.auth_tag = tag
  cipher.auth_data = "wrong"
  buffer = +"previous output"
  raise "unverified plaintext returned" unless cipher.update(encrypted, buffer).empty? && buffer.empty?
  begin
    cipher.final
    raise "invalid authentication tag accepted"
  rescue OpenSSL::Cipher::AuthTagError
  end
  begin
    decode.call("different context")
    raise "unexpected success"
  rescue OpenSSL::Cipher::CipherError
  end
end
public_pem = <<~PEM
  -----BEGIN PUBLIC KEY-----
  MCowBQYDK2VwAyEA40NNVQdAHCD0Nz2u3dE8rKH7DU3GHtFYDabixMHKoDQ=
  -----END PUBLIC KEY-----
PEM
parsed_key = OpenSSL::PKey.read(public_pem)
raise unless parsed_key.public? && !parsed_key.private?
raise unless parsed_key.public_to_pem == public_pem
raise unless OpenSSL::PKey.read(parsed_key.public_to_der).public_to_pem == public_pem
begin
  OpenSSL::PKey.read("invalid key")
  raise "invalid key accepted"
rescue OpenSSL::PKey::PKeyError
end
raise unless OpenSSL::OPENSSL_VERSION_NUMBER >= 0x30000000
raise unless OpenSSL::OPENSSL_LIBRARY_VERSION.include?("OpenSSL")
[OpenSSL::X509.method(:__native_name), OpenSSL::X509.method(:__certificate),
 OpenSSL::X509.method(:__request), OpenSSL::ASN1.method(:__decode),
 OpenSSL::PKey.method(:__export), OpenSSL::PKey.method(:__rsa_public),
 OpenSSL::PKey.method(:__operate), OpenSSL.method(:__bn), OpenSSL.method(:__tls_events), OpenSSL.method(:__session),
 OpenSSL.method(:__tls_cache), OpenSSL.method(:__tls_cached_open), OpenSSL::PKey.method(:__param), OpenSSL::PKey.method(:__derive),
 OpenSSL::PKey.method(:__generate_progress), OpenSSL::PKey.method(:__signature)].each do |method|
  raise method.inspect unless method.source_location.first.include?("/gruby_entry_")
end
raise unless OpenSSL::VERSION == "4.1.0" && OpenSSL.debug == false
mac_input = +"guest\0key"
mac_key = OpenSSL::PKey.generate_key("HMAC", key: mac_input)
expected_mac = OpenSSL::HMAC.digest("SHA256", mac_input, "payload")
mac_input.clear
raise "PKey HMAC" unless mac_key.sign("SHA256", "payload") == expected_mac
raise "HMAC key copy" unless mac_key.raw_private_key == "guest\0key"
if OpenSSL::OPENSSL_VERSION_NUMBER >= 0x30500000
  %w[X25519 ML-KEM-512 ML-KEM-768 ML-KEM-1024].each do |algorithm|
    secret_key = OpenSSL::PKey.generate_key(algorithm)
    public_only = OpenSSL::PKey.new_raw_public_key(algorithm, secret_key.raw_public_key)
    ciphertext, secret = public_only.encapsulate
    from_der = OpenSSL::PKey.read(secret_key.private_to_der)
    raise "PKey round trip" unless from_der.decapsulate(ciphertext) == secret
    begin
      public_only.decapsulate(ciphertext)
      raise "missing private key"
    rescue OpenSSL::PKey::PKeyError
    end
  end
end
extension = OpenSSL::X509::Extension.new("1.2.3.4", "abc")
extension.oid = "1.2.3.5"
extension.value = "abc\0def"
extension.critical = true
copy = OpenSSL::X509::Extension.new(extension.to_der)
raise unless copy.critical? && copy.oid == "1.2.3.5" && copy.value_der == "abc\0def"
large = OpenSSL::BN.new(2**129 + 13)
raise unless (large.sqr / large) == [large, 0]
raise unless Marshal.load(Marshal.dump(-large)) == -large
raise unless OpenSSL::BN.new((-large).to_s(0), 0) == -large
begin
  large / 0
  raise "accepted zero divisor"
rescue OpenSSL::BNError
end
raise unless (large + 1).to_i == 2**129 + 14
rsa = OpenSSL::PKey::RSA.new(2048)
raise unless rsa.n.num_bits == 2048 && rsa.e == 65537 && rsa.public_key.d.nil?
raise unless rsa.public_key.verify("SHA256", rsa.sign("SHA256", "test"), "test")
raise unless OpenSSL::PKey::RSA.generate(2048) { break :stopped } == :stopped
password = "pass\0word"
encrypted = rsa.private_to_pem("aes-256-cbc", password)
raise unless encrypted.start_with?("-----BEGIN ENCRYPTED PRIVATE KEY-----")
raise unless OpenSSL::PKey.read(encrypted) { |writing| raise if writing; password }.n == rsa.n
begin
  OpenSSL::PKey.read(encrypted, "pass")
  raise "password truncated at NUL"
rescue OpenSSL::PKey::PKeyError
end
[nil, "unsupported"].each do |cipher|
  begin
    rsa.private_to_der(cipher, password)
    raise "unexpected unencrypted export"
  rescue OpenSSL::PKey::PKeyError
  end
end
opts = {rsa_padding_mode: "oaep", rsa_oaep_md: "SHA256"}
wrapped = rsa.public_key.encrypt("payload", opts)
raise unless rsa.decrypt(wrapped, opts) == "payload"
sig = rsa.sign_pss("SHA256", "data", salt_length: :digest, mgf1_hash: "SHA256")
raise unless rsa.public_key.verify_pss("SHA256", sig, "data", salt_length: :auto, mgf1_hash: "SHA256")
raise if rsa.public_key.verify_pss("SHA256", sig, "changed", salt_length: :auto, mgf1_hash: "SHA256")
begin
  rsa.encrypt("payload", unknown: "ignored")
  raise "accepted unknown control"
rescue OpenSSL::PKey::PKeyError
end
name = OpenSSL::X509::Name.parse("/C=JP/CN=guest")
raise unless name.to_utf8 == "CN=guest,C=JP"
key = OpenSSL::PKey::EC.generate("prime256v1")
other = OpenSSL::PKey::EC.generate("prime256v1")
pub = OpenSSL::PKey.read(key.public_to_der)
raise unless key.derive(other) == other.derive(pub)
params = OpenSSL::PKey.generate_parameters("DH", group: "ffdhe2048")
raise unless params.p.num_bits == 2048 && params.g.to_i == 2 && params.params_ok?
alice = OpenSSL::PKey.generate_key(params)
bob = OpenSSL::PKey.generate_key(OpenSSL::PKey::DH.new(params.to_der))
raise unless alice.derive(bob) == bob.derive(alice)
raise unless OpenSSL::PKey.generate_key("EC", ec_paramgen_curve: "prime256v1").private?
begin
  OpenSSL::PKey.generate_parameters("DH", group: "invalid")
  raise "invalid group accepted"
rescue OpenSSL::PKey::PKeyError
end
%i[__ec_field __ec_point __ec_operation __ec_check __ec_curves].each do |entry|
  raise unless OpenSSL::PKey.method(entry).source_location.first.include?("/gruby_entry_")
end
raise unless key.check_key && pub.check_key && pub.private_key.nil?
raise unless key.group == OpenSSL::PKey::EC::Group.new(key.group.to_der)
raise unless key.public_key == pub.public_key
raise unless OpenSSL::PKey::EC::Point.new(key.group, pub.public_key.to_octet_string(:compressed)) == key.public_key
raise unless key.group.generator.mul(key.private_key) == key.public_key
raise unless key.dh_compute_key(other.public_key) == other.dh_compute_key(key.public_key)

if OpenSSL::OPENSSL_VERSION_NUMBER >= 0x30200000
  %i[__hpke_setup __hpke].each do |entry|
    raise unless OpenSSL.method(entry).source_location.first.include?("/gruby_entry_")
  end
  suite = OpenSSL::HPKE::Suite.new("X25519", "hkdf-sha256", "aes-128-gcm")
  recipient = OpenSSL::HPKE.keygen(suite)
  sender = OpenSSL::HPKE::Context::Sender.new(suite)
  receiver = OpenSSL::HPKE::Context::Receiver.new(suite)
  enc = sender.encap(recipient.raw_public_key, "context")
  receiver.decap(enc, recipient, "context")
  3.times do |i|
    text = "message-#{i}\0"
    raise unless receiver.open("meta", sender.seal("meta", text)) == text
  end
  raise unless receiver.export(32, "data") == sender.export(32, "data")
  begin
    receiver.open("wrong", sender.seal("meta", "secret"))
    raise "accepted incorrect associated data"
  rescue OpenSSL::HPKE::HPKEError
  end
  old = sender.instance_variable_get(:@token)
  sender.close
  receiver.close
  replacement = OpenSSL::HPKE::Context::Sender.new(suite)
  begin
    OpenSSL.__hpke(old, 5, [])
    raise "stale HPKE handle accepted"
  rescue ArgumentError
  end
  replacement.close
end
raise unless key.get_param("group") == "prime256v1"
sig = key.sign("SHA256", "message")
raise unless pub.verify("SHA256", sig, "message")
raise if pub.verify("SHA256", sig, "modified") || other.verify("SHA256", sig, "message")
begin
  pub.sign("SHA256", "message")
  raise "public key accepted for signing"
rescue OpenSSL::PKey::PKeyError
end

cert = OpenSSL::X509::Certificate.new
cert.version = 2
cert.serial = 2**80 + 17
cert.subject = cert.issuer = name
cert.not_before = Time.at(1)
cert.not_after = Time.at(2_000_000_000)
cert.public_key = pub
cert.add_extension(OpenSSL::X509::ExtensionFactory.new.create_extension("basicConstraints", "CA:FALSE", true))
cert.add_extension(OpenSSL::X509::ExtensionFactory.new.create_extension("subjectAltName", "DNS:guest"))
cert.sign(key, "SHA256")
copy = OpenSSL::X509::Certificate.new(cert.to_pem)
raise unless copy == cert && copy.serial == cert.serial && copy.verify(pub)
raise if copy.verify(other) || copy.check_private_key(other)
raise unless copy.extensions.first.critical? && copy.extensions.first.value == "CA:FALSE"

store = OpenSSL::X509::Store.new
raise if store.verify(copy, [cert])
raise unless store.error == OpenSSL::X509::V_ERR_DEPTH_ZERO_SELF_SIGNED_CERT
store.add_cert(cert)
store.time = Time.at(1_000_000_000)
raise unless store.verify(copy) && store.chain == [cert] && store.error == OpenSSL::X509::V_OK

spki = OpenSSL::Netscape::SPKI.new
spki.public_key = pub
spki.challenge = "guest nonce"
spki.sign(key, "SHA256")
raise unless OpenSSL::Netscape::SPKI.new(spki.to_pem).verify(pub)
changed = spki.dup
changed.challenge = "different nonce"
raise if changed.verify(pub)
raise unless spki.verify(pub)
begin
  OpenSSL::Netscape::SPKI.new("invalid")
  raise "invalid SPKI accepted"
rescue OpenSSL::Netscape::SPKIError
end

p7 = OpenSSL::PKCS7
raise unless OpenSSL.method(:__pkcs7).source_location.first == OpenSSL.method(:__tls).source_location.first
payload = "detached\x00message".b
signed = p7.sign(cert, key, payload, [], p7::BINARY | p7::DETACHED)
parsed = p7.new(signed.to_pem)
raise unless parsed.detached? && parsed.signers.first.serial == cert.serial
raise unless parsed.verify([], store, payload) && parsed.data == payload
raise if parsed.verify([], store, "changed")
raise unless parsed.error_string
raise unless parsed.verify([], store, payload) && parsed.error_string.nil?
begin
  p7.new("invalid")
  raise "invalid PKCS7 accepted"
rescue p7::PKCS7Error
end

ocsp = OpenSSL::OCSP
raise unless OpenSSL.method(:__ocsp).source_location.first == OpenSSL.method(:__tls).source_location.first
cid = ocsp::CertificateId.new(copy, cert, "SHA256")
raise unless cid.serial == cert.serial && cid.cmp(ocsp::CertificateId.new(cid.to_der))
request = ocsp::Request.new.add_certid(cid).add_nonce
response = ocsp::BasicResponse.new
raise unless response.copy_nonce(request) == 1 && request.check_nonce(response) == 1
other_response = response.dup.add_status(cid, ocsp::V_CERTSTATUS_GOOD, nil, nil, -60, 600, [])
raise unless response.responses.empty? && other_response.find_response(cid).check_validity
other_response.sign(cert, key, [])
raise unless ocsp::Response.create(ocsp::RESPONSE_STATUS_SUCCESSFUL, other_response).basic.to_der == other_response.to_der
request.sign(cert, key, [])
events = []
store.verify_callback = proc { |ok, ctx| events << [ctx.error_depth, ctx.current_cert]; ok }
raise unless request.verify([], store) && events.include?([0, cert])
store.verify_callback = proc { false }
raise if request.verify([], store)
store.verify_callback = nil
begin
  ocsp::Request.new(request.to_der + "trailing")
  raise "OCSP trailing input accepted"
rescue ocsp::OCSPError
end
raise unless request.verify([], store)
expired = OpenSSL::X509::StoreContext.new(store, cert)
expired.time = Time.at(2_000_000_001)
raise if expired.verify
raise unless expired.error == OpenSSL::X509::V_ERR_CERT_HAS_EXPIRED
raise unless expired.current_cert == cert && expired.error_depth.zero?
raise unless store.verify(copy)
raise if OpenSSL::X509::Store.new.verify(cert)
# A self-signed trust anchor alone does not require a CRL. Verify an
# issued leaf so a missing revocation list must reject the chain.
ca = OpenSSL::X509::Certificate.new
ca.version, ca.serial = 2, 1
ca.subject = ca.issuer = OpenSSL::X509::Name.parse("/CN=issuer")
ca.public_key = other
ca.not_before, ca.not_after = cert.not_before, cert.not_after
ca.add_extension(OpenSSL::X509::ExtensionFactory.new.create_extension("basicConstraints", "CA:TRUE", true))
ca.sign(other, "SHA256")
leaf = OpenSSL::X509::Certificate.new(cert.to_der)
leaf.issuer = ca.subject
leaf.sign(other, "SHA256")
bundle = OpenSSL::PKCS12.create("secret", "client", key, leaf, [ca])
bundle.set_mac("secret", "test-salt", 2048, "SHA256")
decoded = OpenSSL::PKCS12.new(bundle.to_der, "secret")
raise unless decoded.certificate == leaf && decoded.ca_certs == [ca]
raise unless decoded.certificate.check_private_key(decoded.key)
begin
  OpenSSL::PKCS12.new(bundle.to_der, "wrong")
  raise "accepted incorrect PKCS12 password"
rescue OpenSSL::PKCS12::PKCS12Error
end
anchors = OpenSSL::X509::Store.new.add_cert(ca)
raise unless anchors.verify(leaf)
anchors.flags = OpenSSL::X509::V_FLAG_CRL_CHECK
raise if anchors.verify(leaf)
raise unless anchors.error == OpenSSL::X509::V_ERR_UNABLE_TO_GET_CRL
crl = OpenSSL::X509::CRL.new
crl.version, crl.issuer = 1, ca.subject
crl.last_update, crl.next_update = Time.now - 60, Time.now + 600
revoked = OpenSSL::X509::Revoked.new
revoked.serial, revoked.time = leaf.serial, Time.now - 60
crl.add_revoked(revoked)
crl.sign(other, "SHA256")
crl = OpenSSL::X509::CRL.new(crl.to_pem)
raise unless crl.verify(other) && crl.by_serial(leaf.serial) == revoked
anchors.add_crl(crl)
raise if anchors.verify(leaf)
raise unless anchors.error == OpenSSL::X509::V_ERR_CERT_REVOKED
seen = []
raise if anchors.verify(leaf) { |ok, ctx| seen << [ok, ctx.error]; ok }
raise unless seen.include?([false, OpenSSL::X509::V_ERR_CERT_REVOKED])
anchors.clear_flags(nil)
raise if anchors.verify(leaf) { |ok, ctx| ok && ctx.current_cert != leaf }
raise unless anchors.error == OpenSSL::X509::V_ERR_CERT_REJECTED
raise unless anchors.verify(leaf)

require "socket"
if defined?(OpenSSL::SSL::DTLSSocket)
  raise unless OpenSSL.method(:__dtls_open).source_location.first.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
  [false, true].each do |trusted|
    local = UDPSocket.new
    remote = UDPSocket.new
    begin
      remote.bind("127.0.0.1", 0)
      local.connect("127.0.0.1", remote.local_address.ip_port)
      remote.connect("127.0.0.1", local.local_address.ip_port)
      issuer = OpenSSL::SSL::SSLContext.dtls
      issuer.add_certificate(copy, key)
      peer = OpenSSL::SSL::SSLContext.dtls
      peer.verify_mode = OpenSSL::SSL::VERIFY_PEER
      peer.cert_store = OpenSSL::X509::Store.new.add_cert(copy) if trusted
      if peer.respond_to?(:srtp_profiles=)
        issuer.srtp_profiles = peer.srtp_profiles = "SRTP_AES128_CM_SHA1_80"
      end
      client = OpenSSL::SSL::DTLSSocket.new(local, peer)
      server = OpenSSL::SSL::DTLSSocket.new(remote, issuer)
      32.times do
        c = client.connect_nonblock(exception: false)
        s = server.accept_nonblock(exception: false)
        break if c == client && s == server
      end
      raise "accepted untrusted DTLS peer" unless trusted
      raise unless client.verify_result.zero? && client.peer_cert == copy
      raise unless client.ssl_version.start_with?("DTLS")
      raise unless !client.respond_to?(:srtp_profile) || client.srtp_profile == "SRTP_AES128_CM_SHA1_80"
      %w[first second].each { |packet| client.syswrite(packet) }
      %w[first second].each { |packet| raise unless server.sysread(64) == packet }
    rescue OpenSSL::SSL::SSLError => error
      raise if trusted || !error.message.include?("certificate verify failed")
    ensure
      local.close
      remote.close
    end
  end
end

def tls_pair(cert, key, verify, host = nil, client_ca: nil, choose_cert: nil, store: nil, configure: nil, context: nil, server_context: nil, resume: nil)
  listener = TCPServer.new("127.0.0.1", 0)
  listener.setsockopt(:TCP, :NODELAY, 1)
  local = TCPSocket.new("127.0.0.1", listener.connect_address.ip_port)
  remote = listener.accept
  server_ctx = OpenSSL::SSL::SSLContext.new
  server_ctx.add_certificate(cert, key)
  client_ctx = OpenSSL::SSL::SSLContext.new
  if client_ca
    server_ctx.client_ca = [client_ca]
    server_ctx.cert_store = OpenSSL::X509::Store.new.add_cert(client_ca)
    server_ctx.cert_store.purpose = OpenSSL::X509::PURPOSE_SSL_CLIENT
    server_ctx.verify_mode = OpenSSL::SSL::VERIFY_PEER | OpenSSL::SSL::VERIFY_FAIL_IF_NO_PEER_CERT
  end
  client_ctx.cert_store = store if store
  client_ctx.client_cert_cb = choose_cert
  client_ctx.verify_mode = verify
  if host
    client_ctx.cert_store = OpenSSL::X509::Store.new.add_cert(cert)
    client_ctx.verify_hostname = true
  end
  configure&.call(client_ctx, server_ctx)
  server = OpenSSL::SSL::SSLSocket.new(remote, server_context || server_ctx)
  client = OpenSSL::SSL::SSLSocket.new(local, context || client_ctx)
  client.hostname = host if host
  client.session = resume if resume
  12.times do
    c = client.connect_nonblock(exception: false)
    s = server.accept_nonblock(exception: false)
    return yield(client, server, remote) if c == client && s == server
  end
  raise "TLS handshake did not finish"
ensure
  local&.close
  remote&.close
  listener&.close
end

tls12 = proc { |_, server| server.max_version = OpenSSL::SSL::TLS1_2_VERSION }
snapshot = tls_pair(copy, key, OpenSSL::SSL::VERIFY_NONE, configure: tls12) { |client, _| client.session }
begin
  OpenSSL::SSL::Session.new("not a session")
  raise "invalid session accepted"
rescue ArgumentError
end
raise "session snapshot" unless snapshot == OpenSSL::SSL::Session.new(snapshot.to_pem)
original = snapshot.to_der
duplicate = snapshot.dup
duplicate.timeout = 45
duplicate.time = 2**31 + 10
raise "session time" unless duplicate.time.to_i == 2**31 + 10 && duplicate.timeout == 45
raise "shared session state" unless snapshot.to_der == original && duplicate.to_der != original
raise "session inspect" if snapshot.inspect.include?("@der")
raise "session ID" unless OpenSSL::SSL::Session.new(original).id == snapshot.id

cache = OpenSSL::SSL::SSLContext.new
cache.session_cache_mode = OpenSSL::SSL::SSLContext::SESSION_CACHE_CLIENT
cache.cert_store = OpenSSL::X509::Store.new.add_cert(copy)
cache.verify_mode = OpenSSL::SSL::VERIFY_PEER
cache.verify_hostname = true
created, removed, verified_peers = [], [], []
cache.session_new_cb = ->(pair) { created << pair }
cache.session_remove_cb = ->(pair) { removed << pair }
cache.verify_callback = proc { |ok, _| verified_peers << ok; ok }
2.times do |index|
  tls_pair(copy, key, cache.verify_mode, "guest", configure: tls12, context: cache) do |client, _|
    session = client.session
    raise "session generation" unless created.last == [client, session]
    raise "cache context" unless cache.session_cache_stats[:connect_good] == index + 1
    raise "session removal" unless cache.session_remove(session.dup) && !cache.session_remove(session)
    raise "remove notification" unless removed.last == [cache, session]
  end
end
raise "shared verification state" unless verified_peers == [true, true]
begin
  tls_pair(copy, key, cache.verify_mode, "wrong", configure: tls12, context: cache) { raise "accepted wrong host with cache" }
rescue OpenSSL::SSL::SSLError
  raise unless verified_peers.last == false
end

# TLS 1.2 tickets belong to the issuing context. Even if the caller supplies
# a valid ticket, a verified connection must recheck the peer and hostname.
ticket_server = lambda do
  ctx = OpenSSL::SSL::SSLContext.new
  ctx.add_certificate(copy, key)
  ctx.max_version = OpenSSL::SSL::TLS1_2_VERSION
  ctx.options &= ~OpenSSL::SSL::OP_NO_TICKET
  ctx.session_cache_mode = OpenSSL::SSL::SSLContext::SESSION_CACHE_OFF
  ctx
end
issuer = ticket_server.call
ticket = tls_pair(copy, key, OpenSSL::SSL::VERIFY_NONE, server_context: issuer) { |client, _| client.session }
[issuer, ticket_server.call].each do |ctx|
  tls_pair(copy, key, OpenSSL::SSL::VERIFY_NONE, server_context: ctx, resume: ticket.dup) do |client, server|
    raise "ticket context isolation" unless [client, server].all? { |s| s.session_reused? == ctx.equal?(issuer) }
  end
end
begin
  tls_pair(copy, key, OpenSSL::SSL::VERIFY_PEER, "other", server_context: issuer, resume: ticket) do
    raise "session skipped hostname verification"
  end
rescue OpenSSL::SSL::SSLError => error
  raise unless error.message.include?("certificate verify failed")
end

# An external ID cache can serve many TLS contexts. A record from another
# server must not be resumed, even when both use the same certificate.
id_server = lambda do
  ctx = OpenSSL::SSL::SSLContext.new
  ctx.cert, ctx.key = copy, key
  ctx.max_version = OpenSSL::SSL::TLS1_2_VERSION
  ctx.options |= OpenSSL::SSL::OP_NO_TICKET
  ctx
end
first, second = id_server.call, id_server.call
offered, stored = tls_pair(copy, key, OpenSSL::SSL::VERIFY_NONE, server_context: first) do |client, server|
  [client.session, server.session]
end
lookups = []
second.session_get_cb = lambda do |pair|
  _, id = pair
  lookups << id
  stored
end
tls_pair(copy, key, OpenSSL::SSL::VERIFY_NONE, server_context: second, resume: offered) do |client, server|
  raise "external cache lookup" unless lookups == [stored.id]
  raise "cross-context session" if client.session_reused? || server.session_reused?
end
failed_cache = id_server.call
failed_cache.session_get_cb = ->(_) { raise "lookup interrupted" }
begin
  tls_pair(copy, key, OpenSSL::SSL::VERIFY_NONE, server_context: failed_cache, resume: offered) do
    raise "ignored cache exception"
  end
rescue RuntimeError => error
  raise unless error.message == "lookup interrupted"
end

# An empty signed CRL permits the chain. The same issuer revoking the
# leaf must stop the handshake with CRL checking enabled.
empty_crl = OpenSSL::X509::CRL.new(crl.to_der)
empty_crl.revoked = []
empty_crl.sign(other, "SHA256")
clean = OpenSSL::X509::Store.new.add_cert(ca).add_crl(empty_crl)
clean.flags = anchors.flags = OpenSSL::X509::V_FLAG_CRL_CHECK
tls_pair(leaf, key, OpenSSL::SSL::VERIFY_PEER, store: clean) do |client, server|
  raise unless client.verify_result == OpenSSL::X509::V_OK
  client.close
  server.close
end
begin
  tls_pair(leaf, key, OpenSSL::SSL::VERIFY_PEER, store: anchors) { raise "accepted revoked peer" }
  raise "expected revoked peer error"
rescue OpenSSL::SSL::SSLError
end

requests = []
choose = lambda do |socket|
  requests << socket.client_ca
  [leaf, key]
end
tls_pair(copy, key, OpenSSL::SSL::VERIFY_NONE, client_ca: ca, choose_cert: choose) do |client, server, _|
  raise unless requests == [[ca.subject]]
  raise unless server.peer_cert == leaf && server.verify_result == OpenSSL::X509::V_OK
  raise unless client.finished_message && client.finished_message == server.peer_finished_message
  raise unless client.peer_finished_message == server.finished_message
end
tls_pair(copy, key, OpenSSL::SSL::VERIFY_NONE, choose_cert: choose) do |client, server, transport|
  raise unless requests.length == 1 && server.peer_cert.nil?
  raise unless client.addr == server.peeraddr && client.peeraddr == server.addr
  material = client.export_keying_material("EXPERIMENTAL", 32, "context")
  raise unless material.bytesize == 32 && material == server.export_keying_material("EXPERIMENTAL", 32, "context")
  raise if material == server.export_keying_material("EXPERIMENTAL", 32, "different")
  raise unless client.cipher == server.cipher && client.cipher[2] > 0
  raise unless client.ssl_version.start_with?("TLS") && client.ssl_version == server.ssl_version
  raise unless server.read_nonblock(1, exception: false) == :wait_readable
  message = "private message\0".b * 256
  client.write(message)
  wire = transport.read_nonblock(16384)
  raise if wire.include?("private message")
  transport.send(:input).prepend(wire)
  raise unless server.sysread(1) == "p" && server.pending == message.bytesize - 1
  raise unless server.read(message.bytesize - 1) == message.byteslice(1..)
  server.write("reply")
  server.close_write
  raise unless client.read == "reply"
  client.close
  server.close
end
begin
  tls_pair(copy, key, OpenSSL::SSL::VERIFY_PEER) { raise "accepted untrusted peer" }
  raise "expected certificate error"
rescue OpenSSL::SSL::SSLError
end

names = []
starts = []
verified = []
callbacks = proc do |client, server|
  client.enable_fallback_scsv
  server.renegotiation_cb = lambda do |socket|
    starts << socket
    begin
      socket.accept_nonblock(exception: false)
      raise "recursive handshake"
    rescue OpenSSL::SSL::SSLError => error
      raise unless error.message.include?("reentered")
    end
  end
  server.servername_cb = proc { |_, name| names << name; nil }
  client.alpn_protocols = ["h2", "http/1.1"]
  server.alpn_select_cb = ->(offers) { offers.last }
  client.verify_callback = proc do |ok, view|
    verified << [ok, view.error_depth, view.current_cert.to_der, view.chain.first.to_der]
    ok
  end
end
tls_pair(copy, key, OpenSSL::SSL::VERIFY_PEER, "guest", configure: callbacks) do |client, server|
  raise "handshake callback" unless starts == [server]
  raise "SNI callback" unless names == ["guest"]
  raise "ALPN negotiation" unless [client, server].all? { |socket| socket.alpn_protocol == "http/1.1" }
  raise "verification callback" unless verified == [[true, 0, copy.to_der, copy.to_der]]
end
cancel = proc { |_, server| server.renegotiation_cb = ->(_) { throw :abort_tls, :stopped } }
result = catch(:abort_tls) do
  tls_pair(copy, key, OpenSSL::SSL::VERIFY_NONE, configure: cancel) { raise "ignored cancellation" }
end
raise "TLS cancellation" unless result == :stopped
reject = proc { |client, _| client.verify_callback = proc { false } }
begin
  tls_pair(copy, key, OpenSSL::SSL::VERIFY_PEER, "guest", configure: reject) { raise "ignored callback rejection" }
rescue OpenSSL::SSL::SSLError => e
  raise unless e.message.include?("certificate verify failed")
end

tls_pair(copy, key, OpenSSL::SSL::VERIFY_PEER, "guest") do |client, server|
  raise unless client.verify_result.zero? && client.peer_cert == copy
  client.close
  server.close
end
begin
  tls_pair(copy, key, OpenSSL::SSL::VERIFY_PEER, "other") { raise "accepted wrong hostname" }
  raise "expected hostname error"
rescue OpenSSL::SSL::SSLError
end

cert.serial += 1
raise if cert.verify(pub)
request = OpenSSL::X509::Request.new
request.subject = name
request.public_key = pub
request.sign(key, "SHA256")
raise unless OpenSSL::X509::Request.new(request.to_der).verify(pub)
request.subject = OpenSSL::X509::Name.parse("/CN=changed")
raise if request.verify(pub)
nested = OpenSSL::ASN1.Sequence([OpenSSL::ASN1.Integer(-129), OpenSSL::ASN1.UTF8String("茶")])
raise unless OpenSSL::ASN1.decode(nested.to_der).to_der == nested.to_der
events = []
begin
  OpenSSL::ASN1.traverse("\x30\x02\x30\x03".b) { |event| events << event }
  raise "invalid DER accepted"
rescue OpenSSL::ASN1::ASN1Error
  raise unless events == [[0, 0, 2, 2, true, :UNIVERSAL, 16]]
end
previous = ENV["OPENSSL_CONF"]
begin
  guest_conf = "/tmp/tls-guest.cnf"
  ENV["OPENSSL_CONF"] = guest_conf
  File.write(guest_conf, <<~CONF)
    openssl_conf = guest
    [guest]
    ssl_conf = contexts
    [contexts]
    system_default = defaults
    [defaults]
    Options = -SessionTicket, -Compression
    MinProtocol = TLSv1.2
    MaxProtocol = TLSv1.3
  CONF
  opts, min, max = OpenSSL::SSL::SSLContext.system_defaults
  raise "guest session ticket option" if (opts & OpenSSL::SSL::OP_NO_TICKET).zero?
  raise "guest protocol bounds" unless [min, max] == [OpenSSL::SSL::TLS1_2_VERSION, OpenSSL::SSL::TLS1_3_VERSION]
  begin
    OpenSSL.__tls_defaults("Certificate=/tmp/ignored", nil, nil)
    raise "unexpected config command"
  rescue ArgumentError
  end
ensure
  ENV["OPENSSL_CONF"] = previous
  File.unlink(guest_conf) if File.exist?(guest_conf)
end

config = OpenSSL::Config.parse("[guest]\nbase=example.org\nname=www.$base\n")
raise unless config["guest"]["name"] == "www.example.org"
[".include /etc/hosts", "foo=\u0024ENV::HOME", ".pragma abspath:on", "x=a\\\n.include other"].each do |text|
  begin
    OpenSSL.__config(text)
    raise "host config directive accepted"
  rescue ArgumentError
  end
end
raise unless OpenSSL.errors.empty?
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} openssl 4.1.0 kdf hmac aes"
