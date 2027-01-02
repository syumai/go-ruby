raise "host interpreter" unless RUBY_PLATFORM == "wasm64-wasi"
raise "unexpected mode" unless %w[link load].include?(GRUBY_NATIVE_MODE)

def check(name, method)
  path = method.source_location&.first
  raise "not using SDK for #{name}" unless path&.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
  raise "bad result from #{name}" unless yield
  puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} #{name} #{GRUBY_NATIVE_GEMS.fetch(name)}"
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

require "racc/parser"
# Racc 1.8.1 tables for expr : NUM '+' NUM.
class SDKSum < Racc::Parser
  Racc_debug_parser = false
  Racc_token_to_s_table = %w[$end error NUM + $start expr]
  Racc_arg = [
    [2,3,4,5,6], [0,1,2,3,4], [-2,-2,-2,-2,-2,7,-1], [-2,1,-1,3,2,nil,nil],
    [1], [1], [nil,nil], [nil,0], 4, [0,0,:racc_error,3,5,:_reduce_1],
    {false => 0, error: 1, NUM: 2, "+" => 3}, 7, 2, true
  ]
  def initialize(tokens = [[:NUM, 2], ["+", nil], [:NUM, 3], [false, nil]])
    @tokens = tokens
  end
  def next_token = @tokens.shift
  def scan(&block) = @tokens.each(&block)
  def _reduce_1(values, stack, result)
    GC.start
    values.first + values.last
  end
end
check("racc", SDKSum.instance_method(:_racc_do_parse_c)) do
  begin
    SDKSum.new([["+", nil]]).do_parse
    raise "invalid token accepted"
  rescue Racc::ParseError
  end
  early = SDKSum.new
  def early._reduce_1(*) = yyaccept
  raise "unexpected yyaccept result" unless early.do_parse.nil?
  SDKSum.new.do_parse == 5 && SDKSum.new.yyparse(SDKSum.new, :scan) == 5
end
