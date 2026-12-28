package ruby_test

import "testing"

func TestHostExtensions(t *testing.T) {
	s := session(t)
	for _, code := range []string{
		`require "pg"; require "mysql2"
 [PG, Mysql2::Client].each do |db|
   begin
     db == PG ? db.connect : db.new
     raise "unexpected database access"
   rescue PG::ConnectionBad, Mysql2::Error => e
     raise unless e.message.include?("not configured")
   end
 end`,
		`require "openssl"
 key = OpenSSL::KDF.hkdf("\x0b"*22,salt:(0..12).to_a.pack("C*"),info:(240..249).to_a.pack("C*"),length:42,hash:"SHA256")
 raise unless key.unpack1("H*")=="3cb25f25faacd57a90434f64d0362f2a2d2d0a90cf1a5a4c5db02d56ecc4c5bf34007208d5b887185865"
 raise unless OpenSSL::Random.random_bytes(32).bytesize == 32
 raise if OpenSSL.secure_compare("ab","cd") || OpenSSL.secure_compare("ab","c")
 raise unless OpenSSL.fixed_length_secure_compare("abc","abc")
 raise unless OpenSSL::KDF.pbkdf2_hmac("password",salt:"salt",iterations:1,length:20,hash:"SHA1").unpack1("H*")=="0c60c80f961f0e71f3a9b524af6012062fe037a6"`,
		`require "bcrypt"
 raise unless $LOADED_FEATURES.include?("bcrypt_ext.so")
 require "racc/parser"
 raise unless Racc::Parser.racc_runtime_type == "c"
 hash=BCrypt::Password.create("ok", cost:4)
 raise unless BCrypt::Password.new(hash.to_s)=="ok" && !(hash=="bad")`,
		`require "nio"
 b=NIO::ByteBuffer.new(16)
 b.put("ruby");b.flip;raise unless b.get=="ruby"
 IO.pipe do |r,w|
  s=NIO::Selector.new
  m=s.register(r,:r)
  raise unless s.select(0).nil?
  w.write("xx")
  raise unless s.select(0)==[m] && m.readable? && r.read(2)=="xx"
  w.close
  raise unless s.select(0)==[m]
  s.close
  raise unless m.closed?
 end`,
		`require "nokogiri"
 doc=Nokogiri::HTML('<main><p class="x">A &amp; B</p><p>C</p></main>')
 raise unless doc.css("main p").size==2 && doc.at_css(".x").text=="A & B"
 xml=Nokogiri::XML('<root><n id="1">ok</n></root>')
 raise unless xml.at_xpath("//n")["id"]=="1" && xml.css("n").text=="ok"`,
	} {
		r, err := s.Eval(t.Context(), code)
		if err != nil || r.Exception != "" {
			t.Errorf("%s: %v %s", code, err, r.Exception)
		}
	}
}
