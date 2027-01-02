# Frozen release tests live in the guest project, with no host project lib/.
name, version, mode, pattern = ARGV.shift(4)
ENV["MT_CPU"] = "0" # WASI has no worker threads. These suites run serially.
abort "wrong runtime" unless %w[wasm32-wasi wasm64-wasi].include?(RUBY_PLATFORM) && GRUBY_NATIVE_MODE == mode &&
  GRUBY_NATIVE_GEMS.fetch(name) == version
if name == "rbs"
  ENV["SSL_CERT_FILE"] = "/rbs-roots.pem" if File.file?("/rbs-roots.pem")
  Dir.chdir("/project")
  # Expose the packaged Ruby sources at the path used by the upstream CLI.
  library = $LOAD_PATH.find { |path| path.end_with?("/gruby_gems/rbs-#{version}/lib") }
  abort "missing packaged RBS library" unless library && File.file?(File.join(library, "rbs.rb"))
  File.symlink(library, "lib")
end
libs = Dir["/vendor/*/lib"]
if File.directory?("/vendor/specifications")
  ENV["GEM_HOME"] = "/vendor"
  ENV["GEM_PATH"] = "/bundle-gems:/vendor:" if name == "rbs"
  Gem.clear_paths if defined?(Gem) && Gem.respond_to?(:clear_paths)
  libs = Dir["/vendor/gems/*/lib"]
end
$LOAD_PATH.unshift(*%w[test test/lib spec].map { |path| File.expand_path(path) }, *libs)
# RBS invokes Bundler in fresh Ruby children. Expose the same pinned gems there.
ENV["RUBYLIB"] = libs.join(File::PATH_SEPARATOR) if name == "rbs"
if name == "ffi"
  ENV["RUBYLIB"] = "/prebuilt"
  ENV["MAKE"] = "ruby /verify_build.rb"
  ENV["FFI_TEST_GC"] = "true"
end
require "rubygems"
if name == "rbs"
  # Register the upstream Gemfile's path dependency in place. Its sig/
  # location is part of the CLI and collection tests.
  path = File.expand_path("test/assets/test-gem")
  fixture = Gem::Specification.load(File.join(path, "amber.gemspec"))
  abort "missing RBS fixture" unless fixture&.full_name == "rbs-amber-1.0.0"
  # Gem.clear_paths rebuilds the index during the RubyGems suite. Keep
  # the fixture discoverable after resets while using its real source path.
  File.symlink(path, File.join(Gem.dir, "gems", fixture.full_name))
  File.write(File.join(Gem.dir, "specifications", fixture.spec_name), fixture.to_ruby)
  Gem::Specification.reset
  installed = Gem::Specification.find_by_name(fixture.name, fixture.version)
  installed.full_gem_path = path
  installed.activate
end
require(name == "nio4r" ? "nio" : name == "io-console" ? "io/console" : name)
entry = case name
when "date" then Date.method(:__native_valid)
when "bigdecimal" then BigDecimal.method(:__native_decimal)
when "json" then JSON.method(:__native_parse)
when "io-console" then IO.instance_method(:goto)
when "openssl" then OpenSSL.method(:fixed_length_secure_compare)
when "prism" then Prism.method(:__native_serialize)
when "rbs" then RBS.method(:__native_parse)
when "msgpack" then MessagePack.method(:__native_pack)
when "nio4r" then NIO::Selector.method(:__native_backends)
when "ffi" then FFI.method(:__native_call)
when "bootsnap" then Bootsnap::LoadPathCache::Native.method(:__native_scan)
when "nokogiri" then Nokogiri::Native.method(:read_memory)
when "sqlite3" then SQLite3::NativeMemory.method(:open)
end
origin = entry.source_location.first
if name == "openssl"
  methods = [OpenSSL.method(:__digest), OpenSSL::PKey.method(:__raw_key),
             OpenSSL::ASN1.method(:__decode), OpenSSL::ASN1.method(:__encode),
             OpenSSL::X509.method(:__certificate), OpenSSL::X509.method(:__request),
             OpenSSL::PKey.method(:__signature), OpenSSL.method(:__config),
             OpenSSL.method(:__bn), OpenSSL.method(:__tls_defaults), OpenSSL.method(:__tls), OpenSSL::PKey.method(:__derive), OpenSSL::PKey.method(:__compare),
             OpenSSL::PKey.method(:__param), OpenSSL::PKey.method(:__generate),
             OpenSSL::PKey.method(:__export), OpenSSL::PKey.method(:__rsa_public),
             OpenSSL::PKey.method(:__generate_progress), OpenSSL::PKey.method(:__operate)]
  ec = %i[__ec_field __ec_point __ec_operation __ec_check __ec_curves].map { |method| OpenSSL::PKey.method(method) }
  hpke = if OpenSSL::OPENSSL_VERSION_NUMBER >= 0x30200000
    [OpenSSL.method(:__hpke_setup), OpenSSL.method(:__hpke)]
  else
    []
  end
  methods.concat(%i[__parameters __parameters_progress __from_params __dh_params].map { |m| OpenSSL::PKey.method(m) })
  sessions = %i[__session __tls_events __tls_cache __tls_cached_open].map { |m| OpenSSL.method(m) }
  if OpenSSL.respond_to?(:__dtls_open) || defined?(OpenSSL::SSL::DTLSSocket)
    abort "missing DTLS API" unless defined?(OpenSSL::SSL::DTLSSocket) && OpenSSL::SSL::SSLContext.respond_to?(:dtls)
    sessions << OpenSSL.method(:__dtls_open)
  end
  methods.concat(ec).concat(hpke).concat(sessions)
  abort "wrong OpenSSL bindings" unless methods.all? { |m| m.source_location&.first == origin }
  puts "UPSTREAM_OPENSSL_SESSION #{sessions.map(&:name).join(' ')} #{origin}"
  puts "UPSTREAM_OPENSSL_BINDINGS #{(ec + hpke).map(&:name).join(' ')} #{origin}"
end
abort "wrong extension" unless origin.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
bindings = case name
when "sqlite3"
  %i[packaged_version prepare step enable_load_extension load_extension_internal].map { |m| SQLite3::NativeMemory.method(m) }
when "nokogiri"
  %i[document_size xpath xpath_functions stylesheet stylesheet_functions html5_document html5_output schema_check schema_include schema_import].map { |m| Nokogiri::Native.method(m) }
when "openssl"
  [OpenSSL::X509.method(:__crl), OpenSSL::X509.method(:__revoked),
   OpenSSL.method(:__store_verify), OpenSSL.method(:__pkcs12),
   OpenSSL.method(:__ocsp), OpenSSL.method(:__ocsp_constants),
   OpenSSL.method(:__pkcs7), OpenSSL.method(:__pkcs7_constants), OpenSSL.method(:__spki)]
else
  []
end
bindings.each do |method|
  abort "wrong #{name} binding #{method.name}" unless method.source_location&.first == origin
  puts "UPSTREAM_NATIVE #{name} #{method.name} #{origin}"
end
if name == "nio4r"
  %i[get << flip reset compact __native_read_from __native_write_to __native_inspect].each do |method|
    location = NIO::ByteBuffer.instance_method(method).source_location&.first
    abort "wrong ByteBuffer method: #{method}" unless location == origin
  end
  puts "UPSTREAM_NATIVE nio4r ByteBuffer #{origin}"
  require "openssl"
  tls = OpenSSL.method(:__tls).source_location.first
  abort "wrong TLS binding" unless tls.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
  puts "UPSTREAM_NATIVE nio4r TLS #{tls}"
end
if name == "ffi"
  %i[__bound_call __extra_call __callback_call].each do |method|
    abort "wrong FFI binding #{method}" unless FFI.method(method).source_location.first == origin
  end
  abort "wrong FFI extension binding" unless FFI::Function.companion_origin == origin
  puts "UPSTREAM_NATIVE ffi EmbedTest.testfunc #{origin}"
  puts "UPSTREAM_NATIVE ffi __bound_call #{origin}"
end
files = if name == "sqlite3" && ARGV.first&.start_with?("test/")
  [File.expand_path(ARGV.shift)]
elsif %w[rbs ffi].include?(name) && !ARGV.empty?
  ARGV.shift(ARGV.length).map { |path| File.expand_path(path) }
else
  Dir.glob("/" + pattern).sort
end
abort "empty suite" if files.empty?
puts "UPSTREAM_PLATFORM #{RUBY_PLATFORM}"
puts "UPSTREAM #{name} #{version} #{mode} #{files.size} #{origin}"
if pattern.start_with?("spec/")
  require "rspec/core"
  require "rspec/expectations"
  require "rspec/mocks"
  status = RSpec::Core::Runner.run(files.dup)
  if name == "ffi"
    abort "FFI GC specs excluded" if RSpec.configuration.exclusion_filter.rules.key?(:gc_dependent)
    puts "UPSTREAM_FFI_GC enabled"
  end
  # RSpec also records attempted files that failed during load. The report
  # checks its outside-example error count separately.
  missing = files.reject { |file| RSpec.configuration.loaded_spec_files.include?(file) }
  abort "RSpec did not visit #{missing.inspect}" unless missing.empty?
  puts "UPSTREAM_VISITED #{name} #{mode} #{files.size}"
  exit status
elsif %w[sqlite3 nokogiri bootsnap].include?(name)
  require "minitest/autorun"
  files.each { |file| require file }
  puts "UPSTREAM_LOADED #{name} #{mode} #{files.size}"
else
  require "test/unit"
  Test::Unit::AutoRunner.need_auto_run = false
  require "helper" if %w[bigdecimal date io-console].include?(name)
  if name == "rbs" && files.one?
    $0 = files.first
    GuestProcess.load_main($0)
  else
    files.each { |file| require file }
  end
  puts "UPSTREAM_LOADED #{name} #{mode} #{files.size}"
  options = ["--no-use-color"]
  options << "--verbose" if %w[bigdecimal prism].include?(name)
  # OpenSSL defines tests conditionally based on the linked library.
  # Record the selected cases so version changes can be audited by name.
  if name == "openssl"
    abort "missing BN prime tests" unless OpenSSL::TestBN.method_defined?(:test_prime)
    puts "UPSTREAM_OPENSSL #{OpenSSL::OPENSSL_VERSION} / #{OpenSSL::OPENSSL_LIBRARY_VERSION}"
    options << "--verbose"
  end
  exit(Test::Unit::AutoRunner.run(false, nil, options) ? 0 : 1)
end
