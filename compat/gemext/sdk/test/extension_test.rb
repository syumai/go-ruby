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
