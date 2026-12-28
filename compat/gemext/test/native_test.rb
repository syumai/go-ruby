# Exercise the C entry points, including those that need their Ruby wrapper first.
def check(name, *features)
  raise "#{name} returned the wrong result" unless yield
  features.each do |feature|
    raise "missing native feature #{feature}" unless $LOADED_FEATURES.include?("#{feature}.so")
  end
  puts "ok #{name} #{GRUBY_NATIVE_GEMS.fetch(name)}"
end

check("bcrypt", "bcrypt_ext") do
  require "bcrypt"
  BCrypt::Password.create("tea", cost: 4) == "tea"
end
check("bigdecimal", "bigdecimal") do
  require "bigdecimal"
  BigDecimal("1.2") * 2 == BigDecimal("2.4")
end
check("date", "date_core") do
  require "date"
  Date.iso8601("2026-12-29").year == 2026
end
check("json", "json/ext/generator", "json/ext/parser") do
  require "json"
  JSON::VERSION == GRUBY_NATIVE_GEMS["json"] && JSON.parse(JSON.generate([1, 2])) == [1, 2]
end
check("msgpack", "msgpack/msgpack") do
  require "msgpack"
  MessagePack::VERSION == GRUBY_NATIVE_GEMS["msgpack"] && MessagePack.unpack([42].to_msgpack) == [42]
end
check("sqlite3", "sqlite3/sqlite3_native") do
  require "sqlite3"
  db = SQLite3::Database.new(":memory:")
  SQLite3::VERSION == GRUBY_NATIVE_GEMS["sqlite3"] && db.get_first_value("SELECT ? * 2", [21]) == 42
ensure
  db&.close
end
check("strscan", "strscan") do
  require "strscan"
  StringScanner.new("abc").scan(/ab/) == "ab"
end
check("stringio", "stringio") do
  require "stringio"
  StringIO.new("abc").read == "abc"
end
check("erb", "erb/escape") do
  require "erb"
  ERB::Util.html_escape("<") == "&lt;"
end
check("prism", "prism/prism") do
  require "prism"
  Prism.parse("x = 2").success?
end
check("racc", "racc/cparse") do
  require "racc/parser"
  Racc::Parser.racc_runtime_type == "c"
end
check("websocket-driver", "websocket_mask") do
  require "websocket_mask"
  WebSocket::Mask.mask("aaaa", "bbbb") == "\x03" * 4
end
check("puma", "puma/puma_http11") do
  require "puma/puma_http11"
  Puma::HttpParser.new
end
check("bootsnap", "bootsnap/bootsnap") do
  require "bootsnap"
  Bootsnap::CompileCache::Native
end
check("debug", "debug/debug") do
  require "debug/frame_info"
  DEBUGGER__::FrameInfo
end
check("rbs", "rbs_extension") do
  require "rbs"
  RBS::Parser.parse_type("Integer").to_s == "Integer"
end
