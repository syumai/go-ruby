raise "host interpreter" unless RUBY_PLATFORM == "wasm32-wasi"
raise "unexpected mode" unless %w[link load].include?(GRUBY_NATIVE_MODE)

def check(name, method)
  path = method.source_location&.first
  raise "not using SDK for #{name}" unless path&.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
  raise "bad result from #{name}" unless yield
  puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} #{name} #{GRUBY_NATIVE_GEMS.fetch(name)}"
end

require "bcrypt"
check("bcrypt", BCrypt::Engine.method(:__bc_crypt)) do
  hash = BCrypt::Password.create("tea", cost: 4)
  hash == "tea" && hash != "coffee"
end

require "erb"
check("erb", ERB::Util.method(:html_escape)) do
  text = "unchanged"
  ERB::Util.html_escape(text).equal?(text) &&
    ERB::Util.html_escape("珈琲<&") == "珈琲&lt;&amp;" &&
    ERB::Util.html_escape(42) == "42"
end

require "websocket_mask"
check("websocket-driver", WebSocket::Mask.method(:mask)) do
  data = "\0\xff\x10".b
  masked = WebSocket::Mask.mask(data, "abcd")
  masked != data && WebSocket::Mask.mask(masked, "abcd") == data &&
    WebSocket::Mask.mask(data, nil).equal?(data)
end

require "fast_blank"
check("fast_blank", "".method(:blank?)) do
  " \r\n".blank? && !"abc".blank? && "　".blank_as? && !"\0".blank_as?
end

require "fast-stemmer"
check("fast-stemmer", Stemmer.method(:stem_word)) { "riding".stem == "ride" }

require "levenshtein"
check("levenshtein", Levenshtein.method(:distance_fast)) do
  Levenshtein.distance("kitten", "sitting") == 3 &&
    Levenshtein.distance_fast(*Levenshtein::Util.pool("kitten".chars, "sitting".chars), nil) == 3 &&
    Levenshtein.distance_fast(*Levenshtein::Util.pool(%w[a b a], %w[b a b]), nil) == 2 &&
    Levenshtein.distance(%w[a b a], %w[b a b]) == 2
end

require "jaro_winkler"
check("jaro_winkler", JaroWinkler.method(:similarity)) do
  begin
    JaroWinkler.similarity("abc", "ab", weight: 0.3)
    raise "invalid weight accepted"
  rescue JaroWinkler::InvalidWeightError
  end
  JaroWinkler.similarity("豆", "豆") == 1.0 &&
    JaroWinkler.similarity("Ruby", "RUBY", ignore_case: true) == 1.0 &&
    (JaroWinkler.similarity("MARTHA", "MARHTA") - 0.961111).abs < 0.00001
end

require "murmurhash3"
check("murmurhash3", MurmurHash3::V128.method(:str_hash)) do
  MurmurHash3::V128.str_hash("asdfqwer", 0) == [0xd6d7d367, 0xcb41f064, 0x8973cd72, 0xc345e72e]
end

require "escape_utils"
check("escape_utils", EscapeUtils.method(:escape_xml)) do
  EscapeUtils.escape_xml("<豆>") == "&lt;豆&gt;"
end

require "rdiscount"
check("rdiscount", RDiscount.instance_method(:to_html)) do
  RDiscount.new("**Ruby**").to_html == "<p><strong>Ruby</strong></p>\n"
end

require "ed25519"
check("ed25519", Ed25519.provider.method(:sign)) do
  key = Ed25519::SigningKey.new("a".b * 32)
  message = "sample\0message".b
  key.verify_key.verify(key.sign(message), message)
end

require "bcrypt_pbkdf"
check("bcrypt_pbkdf", BCryptPbkdf::Engine.method(:__bc_crypt_pbkdf)) do
  BCryptPbkdf.key("password", "salt", 32, 4).unpack1("H*") ==
    "5bbf0cc293587f1c3635555c27796598d47e579071bf427e9d8fbe842aba34d9"
end

require "puma"
check("puma", Puma::HttpParser.instance_method(:execute)) do
  parser = Puma.default_http_parser.new
  env = {}
  request = "POST /page?q=1 HTTP/1.1\r\nHost: example.org\r\n"
  offset = parser.execute(env, request, 0)
  raise "premature finish" if parser.finished?
  GC.start
  request << "Content-Length: 3\r\n\r\nabc"
  read = parser.execute(env, request, offset)
  raise "wrong body" unless parser.finished? && parser.body == "abc" && read == request.bytesize - 3
  raise "wrong headers" unless env.values_at("REQUEST_METHOD", "HTTP_HOST", "REQUEST_PATH", "QUERY_STRING") ==
    ["POST", "example.org", "/page", "q=1"]
  parser.reset
  begin
    parser.execute({}, "invalid request\r\n\r\n", 0)
    raise "invalid request accepted"
  rescue Puma::HttpParserError
    true
  end
end
