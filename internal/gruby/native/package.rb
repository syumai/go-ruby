# Executed by the host CRuby selected with GRUBY_RUBY.
require "rubygems/package"
require "rbconfig"
require "digest"
require "json"
require "tmpdir"
require "tempfile"
require "shellwords"
require "fileutils"
require "open-uri"

abort "extconf.rb requires CRuby" unless RUBY_ENGINE == "ruby"
CFG = RbConfig::CONFIG
SDK, DEST, LOCK, PINS, RESOLVE, CACHE, *sources = ARGV
OFFLINE = ENV["GRUBY_OFFLINE"] == "1"
DEFAULTS = DEFAULT_PINS.lines.to_h { |l| n,v,d = l.split; [n,[v,d]] }
SDK_GEMS = DEFAULTS.keys
BOOTSNAP_SOURCE_SHA = "edb8a9b07cec3f0ae9471035a2ec9309abddaa2cbe68d65bf6f2a9701bce4676"
FFI_SOURCE_SHA = "bcd1642e06f0d16fc9e09ac6d49c3a7298b9789bcb58127302f934e437d60acf"
SQLITE_SOURCE_SHA = "7ab9cba9abd35ad1348d0c7f873041f2a7867c1f46dda295218556e75063207c"
CONSOLE_SOURCE_SHA = "1df4aee1622ab6666cd0a5ae5ad9ccc77bddd32d6c3a325fa452011ef1e4b9c1"
DECIMAL_SOURCE_SHA = "786b23cdc1f7d300c68400d618781cf8c812a5eceb657e7792774569a8cae593"
JSON_SOURCE_SHA = "c0bb984ea82012f44b89384d10769b0898030c1068acc5f1cd1b4f2d7ff17759"
MSGPACK_SOURCE_SHA = "c7eab4ba08d2b272bf1d8bf1c2f9342b90d8e7a230efd2bf66389052f123320e"
DATE_SOURCE_SHA = "43ee12d968755d823e88b146f226e4d82895988d213aeb3bba7b2583b5e9ded7"
RBS_SOURCE_SHA = "8a2a1d5c601d2e20561d3a9925a9eb8cdca6480fde5b6ed022e4c325cf3c539a"
PRISM_SOURCE_SHA = "1a12f07cfc8627ae13036759d3b02347752badaadd596a2e98b88d12f38d3ad3"
NIO_SOURCE_SHA = "7ca970108771a5e390395774201714678765f8f7d887dfdc460c517cad465709"
OPENSSL_SOURCE_SHA = "b5e2d34361ff57a5d8d66ca998da106c07810af57c95b840a470edd65bf2f207"
NOKOGIRI_SOURCE_SHA = "7bf9df9f77579df2bb055b9dbf047ab1cdf3a5bc5e4d344f88c0b525959aea9e"
SUBSETS = {
  "sqlite3" => ["2.12.0", SQLITE_SOURCE_SHA],
  "ffi" => ["1.17.4", FFI_SOURCE_SHA],
  "bootsnap" => ["1.27.1", BOOTSNAP_SOURCE_SHA],
  "io-console" => ["0.9.6", CONSOLE_SOURCE_SHA],
  "bigdecimal" => ["4.1.4", DECIMAL_SOURCE_SHA],
  "json" => ["3.3.2", JSON_SOURCE_SHA],
  "msgpack" => ["1.8.8", MSGPACK_SOURCE_SHA],
  "date" => ["3.7.1", DATE_SOURCE_SHA],
  "rbs" => ["4.4.1", RBS_SOURCE_SHA],
  "prism" => ["2.3.0", PRISM_SOURCE_SHA],
  "nio4r" => ["2.8.1", NIO_SOURCE_SHA],
  "openssl" => ["4.1.0", OPENSSL_SOURCE_SHA],
  "nokogiri" => ["1.20.0", NOKOGIRI_SOURCE_SHA]
}
KNOWN = %w[
  bcrypt bigdecimal bootsnap date debug erb json msgpack prism puma racc rbs
  sqlite3 stringio strscan websocket-driver nokogiri pg mysql2 nio4r openssl
  psych ffi io-console zlib digest oj yajl-ruby redcarpet rmagick
  concurrent-ruby-ext bson ruby-prof hiredis-client google-protobuf
]

def fetch(name, version, sha)
  abort "invalid gem name/version" unless name.match?(/\A[\w.-]+\z/) && version.match?(/\A\d[\w.-]*\z/)
  file = "#{name}-#{version}.gem"
  path = File.join(CACHE, file)
  unless sha
    abort "missing source digest for #{file}" if OFFLINE || (!LOCK.empty? && RESOLVE != "true")
    url = "https://rubygems.org/api/v2/rubygems/#{name}/versions/#{version}.json?platform=ruby"
    data = JSON.parse(URI.open(url, &:read))
    abort "invalid metadata for #{file}" unless data.values_at("name","version","platform") == [name,version,"ruby"]
    sha = data.fetch("sha")
  end
  unless File.file?(path)
    abort "offline: missing #{file}" if OFFLINE
    FileUtils.mkdir_p(CACHE)
    Tempfile.create(["download", ".gem"], CACHE) do |tmp|
      URI.open("https://rubygems.org/gems/#{file}") { |io| IO.copy_stream(io, tmp) }
      tmp.close
      abort "checksum mismatch for #{file}" unless Digest::SHA256.file(tmp.path).hexdigest == sha
      File.rename(tmp.path, path)
    end
  end
  abort "checksum mismatch for #{file}" unless Digest::SHA256.file(path).hexdigest == sha
  path
end

def inputs(sources)
  if LOCK.empty?
    return sources.map do |source|
      next File.absolute_path(source) if source.end_with?(".gem")
      name, version = source.split("@", 2)
      pinned, sha = DEFAULTS[name] || SUBSETS[name]
      version ||= pinned
      abort "specify #{name}@VERSION" unless version
      fetch(name, version, version == pinned ? sha : nil)
    end
  end
  lock = File.read(LOCK)
  hashes = {}
  unless PINS.empty?
    File.foreach(PINS) do |line|
      n,v,d = line.split
      next unless n
      abort "conflicting pins for #{n}" if hashes.fetch([n,v],d) != d
      hashes[[n,v]] = d
    end
  end
  lock.scan(/^  ([\w.-]+) \(([\w.]+)\) sha256=(\h{64})$/) do |n,v,d|
    abort "conflicting checksum for #{n}" if hashes.fetch([n,v],d) != d
    hashes[[n,v]] = d
  end
  specs = lock.scan(/^GEM\n((?:[ \t].*\n)*)/).flat_map { |block| block.first.scan(/^    ([\w.-]+) \(([\w.]+)(?:-[^)]*)?\)$/) }
  unless sources.empty?
    # Explicit selection is exact and all-or-nothing, even for lockfiles
    # containing multiple platform variants. Never silently drop a request.
    selected = sources.uniq.map do |name|
      pin = DEFAULTS[name] || SUBSETS[name]
      abort "unknown native SDK gem: #{name}" unless pin
      versions = specs.select { |n,_| n == name }.map(&:last).uniq
      abort "expected one locked version of #{name}" unless versions.size == 1
      version = versions.first
      if (SUBSETS.key?(name) || %w[puma racc].include?(name)) && version != pin.first
        abort "#{name} SDK requires #{pin.first}, lockfile has #{version}"
      end
      digest = hashes[[name, version]] || (version == pin.first ? pin.last : nil)
      abort "unexpected source checksum for #{name}" if SUBSETS.key?(name) && digest != pin.last
      [name, version, digest]
    end
    return selected.map { |args| fetch(*args) }
  end
  available = specs.map(&:first).uniq
  explicit = available & SUBSETS.keys
  warn "Partial native support (select explicitly after -lock FILE -o DIR): #{explicit.join(' ')}" unless explicit.empty?
  other = available & (KNOWN - SDK_GEMS - SUBSETS.keys)
  warn "Outside the native SDK subset (not packaged): #{other.join(', ')}" unless other.empty?
  specs.uniq.select do |n,v|
    if %w[puma racc].include?(n) && v != DEFAULTS.fetch(n).first
      warn "Outside the native SDK subset (not packaged): #{n} #{v}"
      next false
    end
    SDK_GEMS.include?(n)
  end.map do |n,v|
    pinned, sha = DEFAULTS[n]
    fetch(n, v, hashes[[n,v]] || (v == pinned ? sha : nil))
  end
end

def run(*cmd)
  system(*cmd, exception: true)
end

# Run the gem's own configuration, then substitute the SDK for the host
# headers only for the target objects. Never link mkmf's host libruby.
def compile(root, name, ext)
  Dir.chdir(File.join(root, File.dirname(ext))) do
    args = Shellwords.split(ENV["GRUBY_BUILD_#{name.upcase.tr('-', '_')}"].to_s)
    # Have extconf include the gem's Gumbo sources in OBJS so both
    # native modes link the same parser without a host libgumbo.
    args << "--enable-static" << "--gumbo-dev" if name == "nokogiri"
    args << "--enable-system-libffi" if name == "ffi"
    if %w[sqlite3 nokogiri].include?(name)
      # extconf uses the archive inside the pinned source gem. The build
      # helper is a host-only dependency, never part of the guest bundle.
      helper = fetch("mini_portile2", "2.8.9", "0cd7c7f824e010c072e33f68bc02d85a00aeb6fce05bb4819c03dfd3c140c289")
      Gem::Package.new(helper).extract_files("#{root}/portile")
      args << "--disable-system-libraries"
      args << "--with-sqlite-cflags=-DSQLITE_TEMP_STORE=3 -DSQLITE_OMIT_LOAD_EXTENSION -DSQLITE_ENABLE_COLUMN_METADATA" if name == "sqlite3"
    end
    if name == "racc"
      # SDK VALUEs are descriptors. The upstream error shift passes the raw
      # token number instead of the VALUE used in the other error paths.
      src = File.read("cparse.c")
      src.sub!("SHIFT(v, act, ERROR_TOKEN, val);", "SHIFT(v, act, vERROR_TOKEN, val);")
      # The SDK represents integers with descriptors, not immediate pointers.
      src.gsub!("v->t != vFINAL_TOKEN", "!g_identical(v->t, vFINAL_TOKEN)")
      src.gsub!("v->t == vFINAL_TOKEN", "g_identical(v->t, vFINAL_TOKEN)")
      src.sub!("tmp != LONG2NUM(k1)", "!g_identical(tmp, LONG2NUM(k1))")
      # Catch Ruby's nonlocal yyaccept/yyerror inside the live callback.
      src.gsub!("rb_funcall(v->parser, mid,", "g_racc_action(v->parser, mid,")
      File.write("cparse.c", src)
    end
    env = name == "puma" ? {"PUMA_DISABLE_SSL" => "1"} : {}
    env["RUBYLIB"] = "#{root}/portile/lib" if %w[sqlite3 nokogiri].include?(name)
    env["MAKEFLAGS"] = "-j4" if name == "nokogiri"
    run(env, RbConfig.ruby, File.basename(ext), *args)
    if name == "sqlite3"
      paths = Dir.glob("#{root}/ports/*/sqlite3/3.55.0/lib/libsqlite3.a")
      abort "missing packaged SQLite" unless paths.one?
      sqlite_archive = paths.first
      sqlite_include = "-I#{File.dirname(sqlite_archive, 2)}/include"
    end
    File.open("Makefile", "a") do |file|
      file.puts 'puma_http11.o: override CPPFLAGS += -include gruby/puma.h' if name == "puma"
      file.puts 'cparse.o: override CPPFLAGS += -include gruby/racc.h' if name == "racc"
      if name == "openssl"
        file.puts "ossl_kdf.o: override CPPFLAGS += -DGR_OSSL_KDF"
        file.puts %Q{ossl.o ossl_cipher.o ossl_hmac.o ossl_kdf.o ossl_rand.o: override CPPFLAGS += -DGR_OSSL -include "#{SDK}/include/gruby/openssl_api.h"}
        file.puts %Q{ossl_digest.o: override CPPFLAGS += -DGR_OSSL -include "#{SDK}/include/gruby/openssl_digest_api.h"}
        file.puts %Q{ossl_config.o: override CPPFLAGS += -DGR_OSSL -include "#{SDK}/include/gruby/openssl_config_api.h"}
        file.puts %Q{ossl_asn1.o: override CPPFLAGS += -DGR_OSSL -include "#{SDK}/include/gruby/openssl_asn1_api.h"}
        file.puts %Q{ossl_x509cert.o ossl_x509ext.o ossl_x509attr.o ossl_x509req.o: override CPPFLAGS += -DGR_OSSL -include "#{SDK}/include/gruby/openssl_cert_api.h"}
        file.puts "ossl_x509attr.o: override CPPFLAGS += -DGR_OSSL_ATTR"
        file.puts "ossl_x509req.o: override CPPFLAGS += -DGR_OSSL_REQ"
        file.puts "ossl_x509cert.o: override CPPFLAGS += -DGR_OSSL_CERT"
        file.puts %Q{ossl_x509name.o: override CPPFLAGS += -DGR_OSSL -include "#{SDK}/include/gruby/openssl_name_api.h"}
        file.puts %Q{ossl_ssl.o: override CPPFLAGS += -DGR_OSSL -include "#{SDK}/include/gruby/openssl_tls_api.h"}
        file.puts %Q{ossl_ssl_session.o: override CPPFLAGS += -DGR_OSSL -include "#{SDK}/include/gruby/openssl_session_api.h"}
        file.puts %Q{ossl_x509store.o: override CPPFLAGS += -DGR_OSSL -include "#{SDK}/include/gruby/openssl_store_api.h"}
        file.puts %Q{ossl_hpke.o: override CPPFLAGS += -DGR_OSSL -include "#{SDK}/include/gruby/openssl_hpke_api.h"}
        file.puts %Q{ossl_pkey_dh.o: override CPPFLAGS += -DGR_OSSL -include "#{SDK}/include/gruby/openssl_dh_api.h"}
        file.puts %Q{ossl_pkey_ec.o: override CPPFLAGS += -DGR_OSSL -include "#{SDK}/include/gruby/openssl_ec_api.h"}
        file.puts %Q{ossl_ocsp.o: override CPPFLAGS += -DGR_OSSL -include "#{SDK}/include/gruby/openssl_ocsp_api.h"}
        file.puts %Q{ossl_ns_spki.o: override CPPFLAGS += -DGR_OSSL -include "#{SDK}/include/gruby/openssl_spki_api.h"}
        file.puts %Q{ossl_pkcs7.o: override CPPFLAGS += -DGR_OSSL -include "#{SDK}/include/gruby/openssl_pkcs7_api.h"}
        file.puts %Q{ossl_pkcs12.o: override CPPFLAGS += -DGR_OSSL -include "#{SDK}/include/gruby/openssl_pkcs12_api.h"}
        file.puts %Q{ossl_x509crl.o ossl_x509revoked.o: override CPPFLAGS += -DGR_OSSL -include "#{SDK}/include/gruby/openssl_crl_api.h"}
        file.puts "ossl_x509revoked.o: override CPPFLAGS += -DGR_OSSL_REVOKED"
        file.puts %Q{ossl_bn.o: override CPPFLAGS += -include "#{SDK}/include/gruby/openssl_bn_api.h"}
        file.puts %Q{ossl_pkey.o: override CPPFLAGS += -include "#{SDK}/include/gruby/openssl_pkey_api.h"}
        file.puts "ossl.o: override CPPFLAGS += -DGR_OSSL_INIT"
        file.puts "ossl_cipher.o: override CPPFLAGS += -DGR_OSSL_CIPHER"
      elsif name == "nokogiri"
        file.puts %Q{util.o hashmap.o: override CPPFLAGS += -include "#{SDK}/include/gruby/nokogiri_gumbo_alloc.h"}
        file.puts %Q{gumbo.o: override CPPFLAGS += -include "#{SDK}/include/gruby/nokogiri_gumbo_api.h"}
        file.puts %Q{nokogiri.o xml_sax_parser.o html4_sax_parser.o html4_element_description.o xml_encoding_handler.o xml_reader.o xml_document.o html4_document.o xml_xpath_context.o html4_entity_lookup.o: override CPPFLAGS += -include "#{SDK}/include/gruby/nokogiri_api.h"}
        file.puts "html4_element_description.o: override CPPFLAGS += -DGR_NOKO_ELEMENT"
        file.puts "xml_encoding_handler.o: override CPPFLAGS += -DGR_NOKO_ENCODING"
        file.puts "xml_reader.o: override CPPFLAGS += -DGR_NOKO_STREAM"
        file.puts "xml_sax_parser.o html4_sax_parser.o: override CPPFLAGS += -DGR_NOKO_SAX"
        file.puts "html4_sax_parser.o: override CPPFLAGS += -DGR_NOKO_HTML_SAX"
        file.puts %Q{xml_element_decl.o xml_attribute_decl.o xml_entity_decl.o: override CPPFLAGS += -DGR_NOKO_DECL -include "#{SDK}/include/gruby/nokogiri_api.h"}
        file.puts %Q{xml_node.o: override CPPFLAGS += -DGR_NOKO_NODE -include "#{SDK}/include/gruby/nokogiri_api.h"}
        file.puts %Q{xslt_stylesheet.o: override CPPFLAGS += -include "#{SDK}/include/gruby/nokogiri_xslt_api.h"}
        file.puts %Q{xml_processing_instruction.o: override CPPFLAGS += -DGR_NOKO_PI -include "#{SDK}/include/gruby/nokogiri_api.h"}
        file.puts %Q{xml_schema.o xml_relax_ng.o: override INCFLAGS := -I"#{@schema_dir}/include" $(INCFLAGS)}
        file.puts %Q{xml_schema.o: override CPPFLAGS += -DGR_NOKO_SCHEMA=0 -include "#{SDK}/include/gruby/nokogiri_api.h"}
        file.puts %Q{xml_relax_ng.o: override CPPFLAGS += -DGR_NOKO_SCHEMA=1 -include "#{SDK}/include/gruby/nokogiri_api.h"}
        file.puts "nokogiri.o: override CPPFLAGS += -DGR_NOKO_INIT"
        file.puts "html4_document.o xml_document.o: override CPPFLAGS += -DGR_NOKO_DOC"
        file.puts "xml_document.o: override CPPFLAGS += -DGR_NOKO_XML_DOC"
        file.puts "xml_xpath_context.o: override CPPFLAGS += -DGR_NOKO_XPATH"
        file.puts "html4_entity_lookup.o: override CPPFLAGS += -DGR_NOKO_ENTITY"
      elsif name == "ffi"
        file.puts %Q{ffi.o Call.o Platform.o: override CPPFLAGS += -include "#{SDK}/include/gruby/ffi_api.h"}
        file.puts "ffi.o: override CPPFLAGS += -DGR_FFI_INIT"
        file.puts "Call.o: override CPPFLAGS += -DGR_FFI_CALL"
        file.puts "Platform.o: override CPPFLAGS += -DGR_FFI_PLATFORM"
        file.puts %Q{AbstractMemory.o: override CPPFLAGS += -include "#{SDK}/include/gruby/ffi_memory.h"}
      elsif name == "sqlite3"
        file.puts %Q{override INCFLAGS := "#{sqlite_include}" $(INCFLAGS)}
        file.puts %Q{$(OBJS): override CPPFLAGS += -include "#{SDK}/include/gruby/sqlite_api.h"}
        file.puts "sqlite3.o: override CPPFLAGS += -DGR_SQL_INIT"
        file.puts "database.o: override CPPFLAGS += -DGR_SQL_DB"
        file.puts "backup.o: override CPPFLAGS += -DGR_SQL_BACKUP"
        file.puts "aggregator.o: override CPPFLAGS += -DGR_SQL_AGG"
        file.puts "statement.o: override CPPFLAGS += -DGR_SQL_STMT"
      elsif name == "json"
        file.puts %Q{$(OBJS): override CPPFLAGS += -include "#{SDK}/include/gruby/json_api.h"}
      elsif name == "msgpack"
        file.puts %Q{$(OBJS): override CPPFLAGS += -include "#{SDK}/include/gruby/msgpack_api.h"}
        file.puts "packer.o packer_class.o: override CPPFLAGS += -DGRUBY_PACK"
        file.puts "packer_class.o: override CPPFLAGS += -DGRUBY_PACK_CLASS"
        file.puts "rmem.o: override CPPFLAGS += -DGRUBY_RMEM"
      elsif name == "bigdecimal"
        file.puts %Q{bigdecimal.o: override CPPFLAGS += -include "#{SDK}/include/gruby/bigdecimal_api.h"}
      elsif name == "date"
        file.puts %Q{date_core.o: override CPPFLAGS += -include "#{SDK}/include/gruby/date_api.h"}
      elsif name == "rbs"
        file.puts %Q{main.o ast_translation.o class_constants.o legacy_location.o rbs_string_bridging.o: override CPPFLAGS += -include "#{SDK}/include/gruby/rbs_api.h"}
      elsif name == "prism"
        file.puts %Q{extension.o api_node.o: override CPPFLAGS += -include "#{SDK}/include/gruby/prism_api.h"}
        file.puts "api_node.o: override CPPFLAGS += -DGRUBY_NODE"
        file.puts "regexp.o: override CPPFLAGS += -Dpm_regexp_parse=gr_upstream_regexp_parse"
      elsif name == "io-console"
        file.puts %Q{console.o: override CPPFLAGS += -include "#{SDK}/include/gruby/console_api.h"}
      else
        file.puts %Q{override INCFLAGS = -I"#{SDK}/include" -I. -I$(srcdir)}
      end
      file.puts <<~MAKE

        gruby-objects: $(OBJS)
        gruby-info:
        \t@echo "$(target_prefix)/$(TARGET)"
        \t@echo "$(OBJS)"
      MAKE
    end
    feature, objects = IO.popen(["make", "-s", "gruby-info"], &:readlines).map(&:strip)
    abort "cannot inspect mkmf targets for #{name}" unless $?.success? && objects && !objects.empty?
    feature = feature.delete_prefix("/")
    abort "bad extension target #{feature}" unless feature.match?(%r{\A(?:[\w-]+/)*\w+\z})
    symbol = "Init_" + File.basename(feature)
    entry = "gruby_entry_" + Digest::SHA256.hexdigest(name + "/" + feature)
    state = "-DGRUBY_MODULE=#{entry}_state"
    File.open("Makefile", "a") do |f|
      f.puts "override CPPFLAGS += #{state}"
      f.puts "bootsnap.o: override CPPFLAGS += -include gruby/bootsnap.h" if name == "bootsnap"
      if name == "nio4r"
        f.puts %Q{override INCFLAGS += -I"#{SDK}/include/gruby/nio"}
        f.puts "bytebuffer.o: override CPPFLAGS += -DGRUBY_NIO_BUFFER"
        # The upstream monitor stores an integer bitmask in a VALUE.
        # Its host descriptor operations are not registered in this SDK.
        f.puts "monitor.o: override CFLAGS += -Wno-int-conversion"
      end
    end
    output = File.join(DEST, "modules", entry)
    abort "duplicate extension #{feature}" if File.exist?(output)
    FileUtils.mkdir_p(output)
    # Discard unregistered host-only APIs after compiling every upstream
    # translation unit. Keep only symbols reachable from the module entry.
    prune = %w[date bigdecimal msgpack json sqlite3 ffi nokogiri openssl].include?(name)
    darwin = RUBY_PLATFORM.include?("darwin")
    flags = prune ? (darwin ? ["-flto"] : %w[-ffunction-sections -fdata-sections]) : []
    run("make", "-j4", "gruby-objects", "CFLAGS=#{CFG['CFLAGS']} -fPIC -Werror=implicit-function-declaration #{flags.join(' ')}")
    cc = Shellwords.split(ENV["CC"] || CFG["CC"])
    adapter = case name
    when "openssl" then ["-include", "gruby/openssl.h", *Shellwords.split(IO.popen(%w[pkg-config --cflags openssl], &:read))]
    when "nokogiri"
      archives = %w[exslt xslt xml2].map do |lib|
        paths = Dir.glob("#{root}/ports/*/*/*/lib/lib#{lib}.a")
        abort "missing packaged lib#{lib}" unless paths.one?
        paths.first
      end
      ["-include", "gruby/nokogiri.h", "-I#{File.dirname(archives.last, 2)}/include/libxml2",
       "-I#{File.dirname(archives.first, 2)}/include"]
    when "ffi" then ["-include", "gruby/ffi_call.h", *Shellwords.split(IO.popen(%w[pkg-config --cflags libffi], &:read))]
    when "sqlite3" then [sqlite_include, "-include", "gruby/sqlite.h", "-I."]
    when "json" then ["-include", "gruby/json.h", *(feature.end_with?("/generator") ? ["-DGR_JSON_GENERATOR"] : [])]
    when "msgpack" then ["-include", "gruby/msgpack.h"]
    when "bigdecimal" then ["-include", "gruby/bigdecimal.h"]
    when "date" then ["-include", "gruby/date.h"]
    when "io-console" then ["-include", "gruby/console.h"]
    when "rbs" then ["-include", "gruby/rbs.h", "-I#{root}/include", "-I#{root}"]
    when "prism" then ["-include", "gruby/prism.h", "-I#{root}/include"]
    else []
    end
    # Use the gem's own feature probe so the adapter and ossl_hpke.o
    # agree even on a provider build without HPKE support.
    if name == "openssl" && File.read("extconf.h").match?(/^#define HAVE_OSSL_HPKE_CTX_NEW\b/)
      adapter << "-DG_HAS_HPKE"
    end
    if name == "openssl" && File.read("extconf.h").match?(/^#define HAVE_SSL_GET_EVENT_TIMEOUT\b/)
      adapter << "-DG_HAS_DTLS"
    end
    adapter << "-DGR_FFI_BINDINGS" if name == "ffi" && @ffi_objects
    run(*cc, "-fPIC", "-O2", *flags, *adapter, state, "-I#{SDK}/include", "-DGRUBY_INIT=#{symbol}",
        "-DGRUBY_ENTRY=#{entry}", "-c", "#{SDK}/entry.c", "-o", "adapter.o")
    obj = "#{output}/module.o"
    inputs = Shellwords.split(objects) + ["adapter.o"]
    inputs = isolate_schema_objects(inputs, cc, flags, darwin) if name == "nokogiri"
    inputs.concat(@ffi_objects) if name == "ffi" && @ffi_objects
    if darwin
      combined = prune ? "combined.bc" : obj
      run("ld", "-r", "-exported_symbol", "_#{entry}", "-o", combined, *inputs)
      run(*cc, "-x", "ir", "-O2", "-fPIC", "-c", combined, "-o", obj) if prune
    else
      gc = prune ? ["--gc-sections", "-u", entry] : []
      run("ld", "-r", *gc, "-o", obj, *inputs)
      run("objcopy", "--keep-global-symbol=#{entry}", obj)
    end
    archives = [sqlite_archive] if name == "sqlite3"
    if archives
      # The archive contains machine code, so bind it after Darwin LTO.
      # Keep the bundled library symbols private to this extension.
      File.rename(obj, "adapter-combined.o")
      if darwin
        run("ld", "-r", "-exported_symbol", "_#{entry}", "-o", obj, "adapter-combined.o", *archives)
      else
        run("ld", "-r", "-o", obj, "adapter-combined.o", *archives)
        run("objcopy", "--keep-global-symbol=#{entry}", obj)
      end
    end
    strict = RUBY_PLATFORM.include?("darwin") ? [] : ["-pthread", "-Wl,-z,defs"]
    libs = []
    if name == "nokogiri"
      refs = IO.popen(["nm", "-u", obj], &:read)
      abort "unresolved packaged XML symbols" unless $?.success? && !refs.match?(/\s_?(?:xml|xslt|exslt)[A-Z]/)
      libs = %w[-lz -lm]
      libs << "-liconv" if darwin
      libs << "-llzma" if refs.match?(/\s_?lzma_/)
      @xml_lzma = libs.include?("-llzma")
    end
    libs = ["-lm"] if name == "sqlite3"
    if %w[openssl ffi].include?(name)
      dep = name == "ffi" ? "libffi" : "openssl"
      libs = Shellwords.split(IO.popen(["pkg-config", "--libs", dep], &:read))
      abort "#{dep} required" unless $?.success?
    end
    run(*cc, "-shared", *strict, obj, *libs, "-o", "#{output}/module.so")
    {feature: feature, entry: entry, objects: Shellwords.split(objects)}
  end
end

# Build the source gem's private schema engine. Older system libxml2
# versions only offer a global resource loader. Bind file reads in the
# schema parsers to a memory reader and hide every libxml symbol.
def nokogiri_schema_library(root, notices)
  dir = File.join(root, "libxml2-2.13.9")
  run("tar", "-xf", "#{root}/ports/archives/libxml2-2.13.9.tar.xz", "-C", root)
  Dir.chdir(dir) do
    terms = File.read("Copyright")
    %w[dict.c list.c].each { |file| terms << "\n" << File.read(file).split("*/", 2).first << "*/\n" }
    File.write("#{notices}/LIBXML2-SCHEMA.LICENSE", "libxml2 2.13.9 (document and schema engines)\n" + terms)
    flags = RUBY_PLATFORM.include?("darwin") ? "-flto" : "-ffunction-sections -fdata-sections"
    run("./configure", "--disable-shared", "--enable-static", "--with-pic", "--without-python",
        "--without-zlib", "--without-lzma", "--without-iconv", "--without-http", "--without-ftp",
        "--without-modules", "--without-catalog", "--without-readline", "--without-history",
        "CFLAGS=-O2 -fPIC #{flags}")
    File.open("Makefile", "a") do |file|
      file.puts "libxml2_la-xmlschemas.lo libxml2_la-relaxng.lo: override CPPFLAGS += -DxmlCtxtReadFile=gr_schema_input"
    end
    run("make", "-j4", "libxml2.la")
    %w[xmlschemas relaxng].each do |parser|
      refs = IO.popen(["nm", "-u", "libxml2_la-#{parser}.o"], &:read)
      abort "unsafe schema resource loader in #{parser}" unless $?.success? &&
        refs.match?(/\b_?gr_schema_input$/) && !refs.include?("xmlCtxtReadFile")
    end
  end
  dir
end

def isolate_schema_objects(inputs, cc, flags, darwin)
  names = %w[xml_schema.o xml_relax_ng.o]
  abort "missing upstream schema objects" unless (names - inputs).empty?
  run(*cc, *flags, "-O2", "-fPIC", "-I#{@schema_dir}/include", "-x", "c", "-c",
      "#{SDK}/include/gruby/nokogiri_grammar.h", "-o", "grammar.o")
  objects = names + ["grammar.o"] + Dir["#{@schema_dir}/libxml2_la-*.o"].sort
  exports = %w[gr_schema_run noko_init_xml_schema noko_init_xml_relax_ng]
  if darwin
    output = "schema.bc"
    run("ld", "-r", *exports.flat_map { |fn| ["-exported_symbol", "_#{fn}"] }, "-o", output, *objects)
  else
    output = "schema.o"
    run("ld", "-r", "--gc-sections", *exports.flat_map { |fn| ["-u", fn] }, "-o", output, *objects)
    run("objcopy", *exports.map { |fn| "--keep-global-symbol=#{fn}" }, output)
  end
  symbols = IO.popen(["nm", "-g", output], &:read)
  abort "schema engine not isolated" unless $?.success? && !symbols.match?(/\s_?xml[A-Z]/)
  inputs - names + [output]
end

def nokogiri_readers(root, lib, archive, notices)
  unless Digest::SHA256.file(archive).hexdigest == NOKOGIRI_SOURCE_SHA
    abort "native Nokogiri readers require the 1.20.0 source gem"
  end
  @schema_dir = nokogiri_schema_library(root, notices)
  warn "Nokogiri native subset: XML/HTML4 memory readers, HTML5 via bundled Gumbo, document XPath, XML reader, HTML4 entities and XSLT (packaged libxml2, libxslt and libexslt)"
  # Keep the gem's entry point and let it load the SDK in place of MRI's
  # extension loader. Its own Ruby API supplies parse, make, Slop and HTML.
  terms = IO.popen(["tar", "-xOf", "#{root}/ports/archives/libxslt-1.1.43.tar.xz", "libxslt-1.1.43/Copyright"], &:read)
  abort "missing libxslt license" unless $?.success? && !terms.empty?
  File.write("#{notices}/LIBXSLT.LICENSE", "libxslt and libexslt 1.1.43\n" + terms)
  sdk = File.read("#{SDK}/include/gruby/nokogiri.rb")
  %w[libxml2 libxslt].each do |library|
    patches = Dir.glob("#{root}/patches/#{library}/*.patch").sort.map { |path| File.basename(path) }
    sdk.sub!("[] # #{library} patches", patches.inspect)
  end
  File.write("#{lib}/gruby_nokogiri_sdk.rb", sdk)
  File.write("#{lib}/nokogiri/extension.rb", "require_relative '../gruby_nokogiri_sdk'\n")
  ["ext/nokogiri/extconf.rb"]
end

def bootsnap_scanner(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == BOOTSNAP_SOURCE_SHA
    abort "native Bootsnap scanner requires the 1.27.1 source gem"
  end
  warn "Bootsnap native subset: guest load path cache and VM-local ISeq/YAML reuse, guest cache files"
  FileUtils.cp("#{SDK}/include/gruby/bootsnap.rb", "#{lib}/bootsnap/bootsnap.rb")
  %w[load_path_cache load_path_cache/path_scanner].each do |part|
    path = "#{lib}/bootsnap/#{part}.rb"
    File.write(path, File.read(path).sub("darwin|linux", "wasi|darwin|linux"))
  end
  # Upstream gates its compiler with the platform check for a disk
  # cache. WASI can compile in the guest without opening host paths.
  cache = "#{lib}/bootsnap/compile_cache.rb"
  File.write(cache, File.read(cache).sub("darwin|linux", "wasi|darwin|linux"))
  store = "#{lib}/bootsnap/load_path_cache/store.rb"
  File.write(store, File.read(store).sub(/^Bootsnap::ExplicitRequire.*msgpack.*$/, 'require "msgpack"'))
  File.write("#{lib}/bootsnap.rb", "require 'rubygems'\n" + File.read("#{lib}/bootsnap.rb"))
  ["ext/bootsnap/extconf.rb"]
end

# A trusted build may supply precompiled objects and an explicit ABI. The
# resulting dispatch table never consults guest paths or dynamic symbols.
def ffi_bindings(lib, notices)
  path = ENV["GRUBY_FFI_BINDINGS"]
  return unless path
  spec = JSON.parse(File.read(path))
  objects = spec.fetch("objects")
  abort "expected absolute FFI object paths" unless objects.is_a?(Array) && !objects.empty? &&
    objects.all? { |p| p.start_with?("/") && p.end_with?(".o") && File.file?(p) }
  types = {
    "char" => ["int8_t", "sint8"], "uchar" => ["uint8_t", "uint8"],
    "short" => ["int16_t", "sint16"], "ushort" => ["uint16_t", "uint16"],
    "int" => ["int32_t", "sint32"], "uint" => ["uint32_t", "uint32"],
    "long" => ["long", "slong"], "ulong" => ["unsigned long", "ulong"],
    "long_long" => ["int64_t", "sint64"], "ulong_long" => ["uint64_t", "uint64"],
    "bool" => ["_Bool", "uint8"], "float" => ["float", "float"],
    "longdouble" => ["long double", "longdouble"],
    "double" => ["double", "double"], "void" => ["void", "void"],
    "bytes" => ["const void *", "pointer"], "cstring" => ["const char *", "pointer"],
    "length" => ["size_t", "ulong"],
    "interior" => ["void *", "pointer"], "int_as_char" => ["int", "sint32"],
    "token" => ["const void *", "pointer"],
    "buffer_out" => ["int64_t *", "pointer"], "echo" => ["void *", "pointer"]
  }
  declarations = []
  entries = []
  functions = {}
  # Homogeneous ABI layouts also describe the integer or floating-point
  # carriers used for unions. No host pointers are valid record members.
  widths, padding = {}, {}
  sizes = {"char"=>1, "uchar"=>1, "short"=>2, "ushort"=>2, "int"=>4, "uint"=>4,
           "long"=>8, "ulong"=>8, "long_long"=>8, "ulong_long"=>8, "float"=>4, "double"=>8}
  spec.fetch("records", {}).each_with_index do |(name, layout), i|
    abort "invalid FFI record" unless /\A[A-Za-z_]\w*\z/.match?(name) && !types.key?(name)
    fields = if Hash === layout
      layout.fetch("fields")
    else
      base, count = layout
      abort "invalid record count" unless Integer === count && count.between?(1, 8)
      Array.new(count, base)
    end
    abort "invalid fields" unless Array === fields && fields.size.between?(1, 8)
    kind = "gr_record_#{i}"
    members = fields.each_with_index.map { |field, k| "#{types.fetch(field).first} f#{k};" }
    declarations << "typedef struct { #{members.join(' ')} } #{kind};"
    width, mask, alignment = 0, 0, 1
    fields.each_with_index do |field, k|
      size = sizes.fetch(field)
      alignment = [alignment, size].max
      width = (width + size - 1) & -size
      declarations << %Q{_Static_assert(offsetof(#{kind}, f#{k}) == #{width}, "unexpected field offset");}
      mask |= ((1 << size) - 1) << width
      width += size
    end
    width = (width + alignment - 1) & -alignment
    declarations << %Q{_Static_assert(sizeof(#{kind}) == #{width}, "unexpected record width");}
    abi = fields.map { |t| "&ffi_type_#{types.fetch(t).last}" }
    declarations << "static ffi_type *#{kind}_members[] = {#{abi.join(', ')}, NULL};"
    declarations << "static ffi_type ffi_type_#{kind} = {sizeof(#{kind}), _Alignof(#{kind}), FFI_TYPE_STRUCT, #{kind}_members};"
    types[name] = [kind, kind]
    types["ref:#{name}"] = types["out:#{name}"] = ["#{kind} *", "pointer"]
    [name, "ref:#{name}", "out:#{name}"].each do |t|
      widths[t] = width
      padding[t] = ((1 << width) - 1) ^ mask
    end
  end
  # Static, typed thunks avoid executable guest memory and ffi_closure_alloc.
  # A bound function may borrow distinct callbacks for the current call.
  callbacks = {}
  spec.fetch("callbacks", {}).each_with_index do |(key, (params, result)), i|
    scalar = %w[char uchar short ushort int uint long ulong long_long ulong_long float double longdouble bool token] + spec.fetch("records", {}).keys + callbacks.keys
    abort "invalid callback" unless /\A[A-Za-z_]\w*\z/.match?(key) && !types.key?(key) &&
      Array === params && params.size <= 4 && (params - scalar - ["cstring"]).empty? &&
      (result == "void" || scalar.include?(result))
    name = "gr_ffi_cb_#{i}"
    ret = types.fetch(result).first
    args = params.each_with_index.map { |arg, j| "#{types.fetch(arg).first} v#{j}" }
    decl = args.empty? ? "void" : args.join(", ")
    declarations << "typedef #{ret} (*#{name}_t)(#{decl});"
    declarations << "static #{ret} #{name}(#{decl}) {"
    declarations << "  VALUE values = rb_ary_new();"
    params.each_index do |j|
      arg = params[j] == "longdouble" ? "gr_ffi_ld_encode(v#{j})" : "rb_str_new((char *)&v#{j}, sizeof(v#{j}))"
      if callbacks.key?(params[j])
        fn, meta = callbacks.fetch(params[j])
        declarations << "  if (v#{j} != #{fn}) gr_ffi_error();"
        arg = "INT2NUM(#{meta[4]})"
      end
      if params[j] == "cstring"
        declarations << "  if (!v#{j} || strnlen(v#{j}, 4096) == 4096) gr_ffi_error();"
        arg = "rb_str_new_cstr(v#{j})"
      end
      arg = "gr_ffi_token(v#{j})" if params[j] == "token"
      declarations << "  gr_ffi_clear_padding(&v#{j}, #{padding.fetch(params[j])}ULL);" if padding.key?(params[j])
      declarations << "  rb_ary_push(values, #{arg});"
    end
    declarations << "  if (!g_ffi_receiver && !rb_block_given_p()) gr_ffi_error();"
    declarations << "  VALUE reply = rb_block_given_p() ? rb_yield_values(2, INT2NUM(#{i}), values) :"
    declarations << %Q{    rb_funcall(g_ffi_receiver, "__ffi_dispatch", 2, INT2NUM(#{i}), values);}
    if result == "void"
      declarations << "  (void)reply;"
    elsif callbacks.key?(result)
      declarations << "  return NIL_P(reply) ? NULL : #{callbacks.fetch(result).first};"
    elsif result == "token"
      declarations << "  Check_Type(reply, T_STRING);"
      declarations << "  if (RSTRING_LEN(reply) != 1) gr_ffi_error();"
      declarations << "  return *RSTRING_PTR(reply) ? &gr_ffi_marker : NULL;"
    elsif result == "longdouble"
      declarations << "  Check_Type(reply, T_STRING);"
      declarations << "  return gr_ffi_ld_decode(RSTRING_PTR(reply), RSTRING_LEN(reply));"
    else
      declarations << "  #{ret} value;"
      declarations << "  Check_Type(reply, T_STRING);"
      declarations << "  if (RSTRING_LEN(reply) != sizeof(value)) gr_ffi_error();"
      declarations << "  memcpy(&value, RSTRING_PTR(reply), sizeof(value));"
      declarations << "  if ((unsigned char)*RSTRING_PTR(reply) > 1) gr_ffi_error();" if result == "bool"
      declarations << "  return value;"
    end
    declarations << "}"
    types[key] = ["#{name}_t", "pointer"]
    wire = lambda do |t|
      next callbacks.fetch(t)[1] if callbacks.key?(t)
      widths.key?(t) ? [:struct, widths.fetch(t)] : t.to_sym
    end
    callbacks[key] = [name, [:callback, params.map(&wire), wire.call(result), nil, i], 0]
  end
  # A callback table is native scratch storage. Only the selected slot is
  # populated, never a pointer-sized word copied from guest memory.
  spec.fetch("callback_tables", {}).each do |key, (signature, slot)|
    thunk, desc, nested = callbacks.fetch(signature)
    abort "invalid callback table" unless /\A[A-Za-z_]\w*\z/.match?(key) &&
      !types.key?(key) && nested.zero? && Integer === slot && slot.between?(0, 7)
    types[key] = ["#{thunk}_t *", "pointer"]
    callbacks[key] = [thunk, desc.dup.tap { |d| d[3] = slot }, slot + 1]
  end
  descriptor = lambda do |t|
    next callbacks[t][1] if callbacks.key?(t)
    next [:out, widths.fetch(t)] if t.start_with?("out:")
    widths.key?(t) ? [t.start_with?("ref:") ? :pointer : :struct, widths.fetch(t)] : t.to_sym
  end
  variadic_callbacks = spec.fetch("variadic_callbacks", {})
  variadic_callbacks.each do |symbol, count|
    abort "invalid variadic symbol" unless spec.fetch("functions").key?(symbol) &&
      Integer === count && count.positive?
  end
  spec.fetch("functions").each do |name, signature|
    args, ret, bytes = signature
    abort "invalid FFI symbol" unless /\A[A-Za-z_]\w*\z/.match?(name)
    abort "invalid FFI arguments" unless args.is_a?(Array) && args.length <= 5 && !args.include?("void")
    outputs = args.each_index.select { |i| args[i].start_with?("out:") }
    abort "invalid record signature" if outputs.size > 1 || ret.start_with?("out:") ||
      args.intersect?(%w[interior int_as_char]) || (ret == "interior" && !args.first&.start_with?("ref:"))
    slots = args.each_index.select { |i| callbacks.key?(args[i]) }
    fixed = variadic_callbacks.fetch(name, 0)
    abort "invalid variadic callback tail" unless fixed == 0 ||
      (Integer === fixed && fixed > 0 && fixed < args.size && slots == (fixed...args.size).to_a)
    abort "invalid callback signature" if slots.size > 2 || callbacks.key?(ret) ||
      (slots.size == 2 && (args[slots.first] == args[slots.last] || slots.any? { |i| callbacks.fetch(args[i]).last > 0 }))
    abort "invalid FFI buffer signature" if %w[bytes length].include?(ret) ||
      (args.include?("bytes") && args.last != "length") ||
      (args.include?("length") && (args.last != "length" || args.count("length") != 1 ||
        !args.intersect?(%w[bytes cstring])))
    abort "invalid echo signature" if args.include?("echo") ||
      (ret == "echo" && args != ["ulong_long"])
    if args.include?("buffer_out")
      abort "invalid FFI output" unless args.last == "buffer_out" && args.count("buffer_out") == 1 &&
        ret == "void" && Integer === bytes && bytes.between?(1, 4096)
    else
      abort "invalid FFI return" if bytes || ret == "buffer_out"
      bytes = 0
    end
    params = args.empty? ? "void" : args.map { |a| types.fetch(a).first }.join(", ")
    params = args.take(fixed).map { |a| types.fetch(a).first }.join(", ") + ", ..." if fixed > 0
    declarations << "extern #{types.fetch(ret).first} #{name}(#{params});"
    params = args.map { |a| "&ffi_type_#{types.fetch(a).last}" }
    params << "NULL" if params.empty?
    functions[name] = [entries.size, args.map(&descriptor), descriptor.call(ret), bytes]
    refs = [ret, *args].map { |t| t.start_with?("ref:", "out:") ? widths.fetch(t) : 0 }
    bools = args.each_index.sum { |i| args[i] == "bool" ? 1 << i : 0 }
    strings = args.each_index.sum { |i| args[i] == "cstring" ? 1 << i : 0 }
    buffers = args.each_index.sum { |i| args[i] == "bytes" ? 1 << i : 0 }
    flags = [strings, buffers, args.last == "length" ? 1 : 0, ret == "cstring" ? 1 : 0]
    flags << [ret, *args].each_with_index.sum { |t, i| t == "longdouble" ? 1 << i : 0 }
    flags << fixed
    flags << (outputs.empty? ? 0 : outputs.first + 1)
    flags << (ret == "interior" ? 1 : 0)
    flags << "#{padding.fetch(ret, 0)}ULL"
    flags << "#{outputs.empty? ? 0 : padding.fetch(args[outputs.first])}ULL"
    nullable = spec.fetch("nullable_callbacks", []).include?(name)
    abort "invalid optional callback" if nullable && (slots.size != 1 || callbacks.fetch(args[slots.first]).last != 0)
    flags << (nullable ? 1 : 0)
    tokens = [ret, *args].each_with_index.filter_map { |t, i| i if t == "token" }
    abort "invalid token binding" unless tokens.empty? || (tokens.size == 1 && slots.size == 1)
    flags << tokens.sum { |i| 1 << i }
    functions[name][7] = true if nullable
    functions[name][6] = [:tail, fixed] if fixed > 0
    unless slots.empty?
      thunk, _, field = callbacks.fetch(args[slots.first])
      flags += ["(void *)#{thunk}", slots.first, field]
      flags += ["(void *)#{callbacks.fetch(args[slots.last]).first}", slots.last] if slots.size == 2
    end
    entries << "{(void *)#{name}, #{args.length}, #{bytes}, #{bools}, &ffi_type_#{types.fetch(ret).last}, {#{params.join(', ')}}, {#{refs.join(', ')}}, #{flags.join(', ')}}"
  end
  # A byte-offset accessor runs on one local cell. Offset arithmetic and
  # reference tracking stay in the guest, even for calls made via __bound_call.
  spec.fetch("accessors", {}).each do |name, (action, kind)|
    abort "invalid FFI accessor" unless /\A[A-Za-z_]\w*\z/.match?(name) && !functions.key?(name) &&
      %w[read write].include?(action) && %w[int long_long pointer].include?(kind)
    ctype = kind == "pointer" ? "void *" : types.fetch(kind).first
    shim = "gr_access_#{entries.size}"
    if action == "read"
      declarations << "extern #{ctype} #{name}(void *, int);"
      body = "#{ctype} result = #{name}(&cell, 0);"
    else
      declarations << "extern void #{name}(void *, int, #{ctype});"
      body = "#{ctype} result; #{name}(&result, 0, cell);"
    end
    declarations << <<~C
      static uint64_t #{shim}(uint64_t bits) {
        #{ctype} cell;
        memcpy(&cell, &bits, sizeof(cell));
        #{body}
        uint64_t output = 0;
        memcpy(&output, &result, sizeof(result));
        return output;
      }
    C
    args = [:pointer, :int]
    args << kind.to_sym if action == "write"
    functions[name] = [entries.size, args, action == "read" ? kind.to_sym : :void, 0, false, [action.to_sym, kind.to_sym]]
    entries << "{(void *)#{shim}, 1, 0, 0, &ffi_type_uint64, {&ffi_type_uint64}, {0}}"
  end
  extras = ["{0}"]
  extra = lambda do |name, args, result, kind, group, proto, codes = ""|
    abort "invalid extra function" unless /\A[A-Za-z_]\w*\z/.match?(name) && !functions.key?(name)
    declarations << "extern #{proto.sub('@', name)};"
    functions[name] = [extras.size, args, result, 0, nil, nil, [kind, codes]]
    extras << %Q{{(void *)#{name}, #{kind}, #{group}, "#{codes}"}}
  end
  spec.fetch("format_outputs", {}).each do |name, (args, ret, codes)|
    abort "invalid format codes" unless /\A[csiljCSILfd]+\z/.match?(codes)
    if args == %w[buffer_out string] && ret == "void"
      extra.call(name, args.map(&:to_sym), :void, 1, 0, "void @(int64_t *, const char *, ...)", codes)
    elsif args == %w[buffer_out int string] && ret == "int"
      extra.call(name, args.map(&:to_sym), :int, 2, 0, "int @(int64_t *, int, const char *, ...)", codes)
    else
      abort "invalid format function"
    end
  end
  spec.fetch("blocking_handles", {}).each do |open, config|
    group = extras.size
    extra.call(open, [], :pointer, 3, group, "void *@(void)")
    extra.call(config.fetch("close"), [:pointer], :void, 4, group, "void @(void *)")
    config.fetch("methods").each do |name, kind|
      case kind
      when "char"
        extra.call(name, [:pointer, :char], :char, 5, group, "char @(void *, char)")
      when "terminated_ints"
        extra.call(name, [:pointer, :int], :char, 6, group, "char @(void *, int, ...)")
      else
        abort "invalid blocking handle method"
      end
    end
  end
  spec.fetch("owned_string_records", []).each do |name|
    extra.call(name, [:int], :struct, 10, 0, "gr_ffi_owned_string @(int, ...)")
  end
  spec.fetch("joined_notifications", {}).each do |name, trigger|
    group = extras.size
    callback = [:callback, [:int], :void]
    if trigger.nil?
      extra.call(name, [callback, :int], :void, 7, group, "void @(void (*)(int), int)")
    else
      extra.call(name, [callback], :void, 8, group, "void @(void (*)(int))")
      extra.call(trigger, [:int], :void, 9, group, "void @(int)")
      functions[trigger][6][1] = group
    end
  end
  abort "empty FFI table" if entries.empty? && extras.size == 1
  entries << "{0}" if entries.empty?
  abort "invalid FFI library" unless String === spec["library"] && !spec["library"].empty?
  if spec["license"]
    FileUtils.cp(spec["license"], "#{notices}/FFI-BINDINGS.LICENSE")
  else
    File.write("#{notices}/FFI-BINDINGS.REVIEW", "Review licenses for #{spec['library']}")
  end
  File.write("#{notices}/FFI-BINDINGS.sha256",
             objects.map { |p| "#{Digest::SHA256.file(p).hexdigest}  #{File.basename(p)}\n" }.join)
  # Only stable, side-effect-free factories are supported. Re-resolve on
  # each call rather than publishing or retaining a native function pointer.
  spec.fetch("stable_functions", {}).each do |name, signature|
    thunk, desc, field = callbacks.fetch(signature)
    abort "invalid factory" unless /\A[A-Za-z_]\w*\z/.match?(name) && !functions.key?(name) &&
      field.zero? && desc[1] == [:int] && desc[2] == :int
    shim = "gr_factory_#{entries.size}"
    declarations << <<~C
      extern #{thunk}_t #{name}(void);
      static unsigned char #{shim}_present(void) { return #{name}() != NULL; }
      static int #{shim}(int value) {
        #{thunk}_t fn = #{name}();
        if (!fn) gr_ffi_error();
        return fn(value);
      }
    C
    call = [entries.size + 1, desc[1], desc[2], 0]
    functions[name] = [entries.size, [], desc, 0, nil, nil, [:factory, call]]
    entries << "{(void *)#{shim}_present, 0, 0, 0, &ffi_type_uint8, {NULL}, {0}}"
    entries << "{(void *)#{shim}, 1, 0, 0, &ffi_type_sint32, {&ffi_type_sint32}, {0}}"
  end
  # Pointer cells live in the guest. Test the native accessor pair using
  # one private marker and restore the original cell before returning.
  cells = {}
  spec.fetch("pointer_variables", {}).each do |key, (get, set)|
    abort "invalid pointer accessor" unless [get, set].all? { |n| /\A[A-Za-z_]\w*\z/.match?(n) && !functions.key?(n) }
    shim = "gr_cell_#{entries.size}"
    declarations << <<~C
      extern void *#{get}(void);
      extern void #{set}(void *);
      static unsigned char #{shim}(unsigned char present) {
        static unsigned char lock;
        while (__atomic_test_and_set(&lock, __ATOMIC_ACQUIRE)) {}
        void *saved = #{get}();
        void *marker = present ? &gr_ffi_marker : NULL;
        #{set}(marker);
        int ok = #{get}() == marker;
        #{set}(saved);
        __atomic_clear(&lock, __ATOMIC_RELEASE);
        return ok;
      }
    C
    cells[key] = [entries.size]
    functions[get] = [entries.size, [], :pointer, 0, nil, nil, [:cell, key]]
    functions[set] = [entries.size, [:pointer], :void, 0, nil, nil, [:cell, key]]
    entries << "{(void *)#{shim}, 1, 0, 0, &ffi_type_uint8, {&ffi_type_uint8}, {0}}"
  end
  if (ext = spec["extension"])
    init = ext.fetch("init")
    abort "invalid companion initializer" unless /\AInit_[a-zA-Z0-9_]+\z/.match?(init)
    declarations << "extern void #{init}(void);"
    declarations << "#define GR_FFI_EXTENSION_INIT #{init}"
  end
  File.write("#{SDK}/include/gruby/ffi_bindings.h", <<~C)
    #{declarations.join("\n")}
    static const gr_ffi_extra gr_ffi_extras[] = {
      #{extras.join(",\n")}
    };
    static const gr_ffi_binding gr_ffi_bindings[] = {
      #{entries.join(",\n")}
    };
  C
  spec.fetch("identities", []).each do |symbol|
    fn = functions.fetch(symbol)
    abort "invalid identity function" unless fn[1] == [fn[2]] && [:ulong, :ulong_long].include?(fn[2])
    fn[4] = true
  end
  variables = spec.fetch("variables", {}).to_h do |name, pair|
    getter, setter = pair.map { |symbol| functions.fetch(symbol) }
    abort "invalid variable accessors" unless getter[1].empty? && setter[1] == [getter[2]] &&
      setter[2] == :void && ![:void, :echo].include?(getter[2])
    [name, [getter[0], setter[0]]]
  end
  File.open("#{lib}/ffi.rb", "a") do |f|
    if ext
      register = ext.fetch("register")
      binding = functions.delete(register) or abort "missing companion registration"
      abort "expected one companion callback" unless binding[1].count { |a| Array === a && a.first == :callback } == 1
      binding[8] = true
      f.puts "FFI::Function.companion(#{ext.inspect}, #{binding.inspect})"
    end
    f.puts "FFI::DynamicLibrary.register(#{spec.fetch('library').dump}, #{functions.inspect}, #{variables.merge(cells).inspect})"
  end
  objects
end

def ffi_calls(root, lib, archive, notices)
  unless Digest::SHA256.file(archive).hexdigest == FFI_SOURCE_SHA
    abort "native FFI requires the 1.17.4 source gem"
  end
  warn "FFI native subset: build-time signatures, system libffi"
  FileUtils.cp("#{SDK}/include/gruby/ffi.rb", "#{lib}/ffi.rb")
  FileUtils.cp("#{SDK}/include/gruby/ffi_memory.rb", "#{lib}/gruby_ffi_memory.rb")
  FileUtils.cp("#{SDK}/include/gruby/ffi_guest.rb", "#{lib}/gruby_ffi_guest.rb")
  FileUtils.cp("#{SDK}/include/gruby/ffi_struct.rb", "#{lib}/gruby_ffi_struct.rb")
  FileUtils.cp("#{SDK}/include/gruby/ffi_variadic.rb", "#{lib}/gruby_ffi_variadic.rb")
  FileUtils.cp("#{SDK}/include/gruby/ffi_dispatcher.rb", "#{lib}/gruby_ffi_dispatcher.rb")
  FileUtils.cp("#{SDK}/include/gruby/ffi_ractor.rb", "#{lib}/gruby_ffi_ractor.rb")
  @ffi_objects = ffi_bindings(lib, notices)
  path = "#{lib}/ffi/library.rb"
  library = File.read(path).sub("require 'ffi/dynamic_library'", "")
  library.sub!(/^    FlagsMap = .*?^    end$/m, "") or abort "missing library flags"
  File.write(path, library)
  ["ext/ffi_c/extconf.rb"]
end

def sqlite_memory(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == SQLITE_SOURCE_SHA
    abort "native SQLite requires the 2.12.0 source gem"
  end
  warn "SQLite native subset: memory databases with packaged SQLite, files use Wasm"
  path = "#{lib}/sqlite3.rb"
  source = File.read(path)
  loader = File.read("#{SDK}/include/gruby/sqlite.rb")
  source.sub!(%r{^require "sqlite3/version_info"$}) { |line| loader + "\n" + line } or abort "missing version info"
  File.write(path, source)
  ["ext/sqlite3/extconf.rb"]
end

def console_output(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == CONSOLE_SOURCE_SHA
    abort "native console output requires the 0.9.6 source gem"
  end
  warn "io-console native subset: ANSI output and virtual terminal modes, no host descriptors"
  names = %w[hide_cursor show_cursor goto goto_column erase_line erase_screen
             cursor_up cursor_down cursor_left cursor_right scroll_forward scroll_backward clear_screen cursor_set]
  File.write("#{lib}/io/console.rb", <<~RUBY)
    class IO
      public #{names.map { |n| n == "cursor_set" ? ":cursor=" : ":" + n }.join(", ")}
    end
  RUBY
  File.open("#{lib}/io/console.rb", "a") { |f| f.puts File.read("#{SDK}/include/gruby/console.rb") }
  FileUtils.cp("#{SDK}/include/gruby/pty.rb", "#{lib}/pty.rb")
  ["ext/io/console/extconf.rb"]
end

def decimal_ops(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == DECIMAL_SOURCE_SHA
    abort "native BigDecimal requires the 4.1.4 source gem"
  end
  warn "BigDecimal native subset: finite comparison and exact multiplication"
  File.open("#{lib}/bigdecimal.rb", "a") { |f| f.puts "\n", File.read("#{SDK}/include/gruby/bigdecimal.rb") }
  ["ext/bigdecimal/extconf.rb"]
end

def json_generator(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == JSON_SOURCE_SHA
    abort "native JSON generator requires the 3.3.2 source gem"
  end
  warn "JSON native subset: UTF-8 generation and parsing"
  File.open("#{lib}/json.rb", "a") { |f| f.puts "\n", File.read("#{SDK}/include/gruby/json.rb") }
  ["ext/json/ext/generator/extconf.rb", "ext/json/ext/parser/extconf.rb"]
end

def msgpack_writer(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == MSGPACK_SOURCE_SHA
    abort "native MessagePack writer requires the 1.8.8 source gem"
  end
  warn "MessagePack native subset: packer, with Wasm unpacker"
  File.open("#{lib}/msgpack.rb", "a") { |f| f.puts "\n", File.read("#{SDK}/include/gruby/msgpack.rb") }
  ["ext/msgpack/extconf.rb"]
end

def date_calendar(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == DATE_SOURCE_SHA
    abort "native date calendar requires the 3.7.1 source gem"
  end
  warn "date native subset: calendar validation, other operations use Wasm date_core"
  File.open("#{lib}/date.rb", "a") { |f| f.puts "\n", File.read("#{SDK}/include/gruby/date.rb") }
  ["ext/date/extconf.rb"]
end

def rbs_parser(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == RBS_SOURCE_SHA
    abort "native RBS parser requires the 4.4.1 source gem"
  end
  warn "RBS native subset: C parser and upstream JRuby deserializer"
  loader = File.read("#{lib}/rbs.rb")
  loader.sub!(/^if RUBY_ENGINE == "jruby".*?^end$/m, "require 'rbs/wasm/location'\nrequire 'rbs/wasm/parser'") or abort "missing RBS loader"
  File.write("#{lib}/rbs.rb", loader)
  FileUtils.cp("#{SDK}/include/gruby/rbs.rb", "#{lib}/rbs/wasm/runtime.rb")
  ["ext/rbs_extension/extconf.rb"]
end

def prism_parser(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == PRISM_SOURCE_SHA
    abort "native Prism parser requires the 2.3.0 source gem"
  end
  warn "Prism native subset: libprism and the upstream Ruby deserializer"
  loader = File.read("#{lib}/prism.rb")
  loader.sub!(/^# This is a Ruby implementation of the prism parser.*\z/m, "") or abort "missing Prism loader"
  # Reuse the pinned Ruby FFI frontend's option validation and serialization
  # without loading its dynamic library or accepting guest memory addresses.
  ffi = File.read("#{lib}/prism/ffi.rb")
  format = ffi[/^    def raise_error_format_type.*?^    end$/m] or abort "missing Prism error formats"
  options = ffi[/^    def dump_options_command_line.*?^    def serialize_options.*?^    end$/m] or abort "missing Prism options"
  loader << "\nmodule Prism\n  class << self\n    private\n#{format}\n#{options}\n  end\nend\n"
  query = ffi[/^      def query_version.*?^      end$/m] or abort "missing Prism string query"
  loader << "\nmodule Prism\n  class StringQuery\n    class << self\n      private\n#{query}\n    end\n  end\nend\n"
  File.write("#{lib}/prism.rb", loader + File.read("#{SDK}/include/gruby/prism.rb"))
  ["ext/prism/extconf.rb"]
end

def nio_buffer(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == NIO_SOURCE_SHA
    abort "native NIO buffer requires the 2.8.1 source gem"
  end
  warn "nio4r native subset: ByteBuffer with Ruby selector, no host descriptors"
  loader = File.read("#{lib}/nio.rb")
  loader.sub!(/^if NIO.pure\?.*\z/m, <<~RUBY) or abort "missing NIO loader"
    require "nio/monitor"
    require "nio/selector"
    require "gruby_extension"
    class NIO::ByteBuffer < GrubyExtension::Data; end
    require "nio4r_ext"
    class NIO::ByteBuffer
      include Enumerable
      def read_from(io)
        return __native_read_from("".b) if remaining.zero?
        data = io.to_io.read_nonblock(remaining, exception: false)
        data.nil? || data == :wait_readable ? 0 : __native_read_from(data)
      end
      def write_to(io)
        return __native_write_to(0) if remaining.zero?
        before = position
        bytes = get
        self.position = before
        count = io.to_io.write_nonblock(bytes, exception: false)
        count == :wait_writable ? 0 : __native_write_to(Integer(count))
      end
      def inspect
        "#<\#{self.class}:0x\#{object_id.to_s(16)} \#{__native_inspect}>"
      end
      private :__native_read_from, :__native_write_to, :__native_inspect
      # Keep the Ruby block in the VM. A yield can relocate TypedData.
      def each
        raise ArgumentError, "no block given" unless block_given?
        index = 0
        while index < limit
          yield self[index]
          index += 1
        end
        self
      end
    end
    NIO::ENGINE = "ruby"
  RUBY
  File.write("#{lib}/nio.rb", loader)
  ["ext/nio4r/extconf.rb"]
end

def openssl_subset(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == OPENSSL_SOURCE_SHA
    abort "native OpenSSL subset requires the 4.1.0 source gem"
  end
  warn "OpenSSL native subset: KDF, HMAC, AES, random bytes, PKey, ASN.1, X.509 and memory BIO TLS (system libssl and libcrypto)"
  FileUtils.cp("#{SDK}/include/gruby/openssl.rb", "#{lib}/openssl.rb")
  %w[asn1 bn config x509 tls hpke ec ocsp pkcs7 spki].each do |part|
    FileUtils.cp("#{SDK}/include/gruby/openssl_#{part}.rb", "#{lib}/openssl/gruby_#{part}.rb")
  end
  File.write("#{lib}/openssl/openssl.cnf", "# Guest defaults. No host providers or configuration files.\n[default]\noid_section = new_oids\n[new_oids]\n")
  ["ext/openssl/extconf.rb"]
end

gems = {}
inputs(sources).each do |archive|
  package = Gem::Package.new(archive)
  spec = package.spec
  name = spec.name
  abort "expected source gem #{spec.full_name}" unless spec.platform == "ruby" && !spec.extensions.empty? && File.basename(archive) == spec.full_name + ".gem"
  abort "duplicate gem #{name}" if gems.key?(name)
  if %w[puma racc].include?(name) && spec.version.to_s != DEFAULTS.fetch(name).first
    abort "#{name} SDK requires #{DEFAULTS.fetch(name).first}"
  end
  warn "Building #{spec.full_name}"
  Dir.mktmpdir do |root|
    root = File.realpath(root)
    package.extract_files(root)
    lib = File.join(DEST,"gems",spec.full_name,"lib")
    FileUtils.mkdir_p(lib)
    FileUtils.cp_r("#{root}/lib/.", lib) if File.directory?("#{root}/lib")
    if name == "racc"
      File.write("#{lib}/racc/cparse.rb", <<~'RUBY')
        class Racc::Parser
          Racc_Runtime_Core_Version_C = "1.8.1"
          Racc_Runtime_Core_Id_C = "cparse"
          private
          def __gruby_racc_action(method, *args)
            status = catch(:racc_jump) { return [0, __send__(method, *args)] }
            [status, nil]
          end
          def __gruby_racc_next(iterator)
            [iterator.next]
          rescue StopIteration
            nil
          end
        end
      RUBY
    end
    %w[stdlib core data].each do |dir|
      FileUtils.cp_r("#{root}/#{dir}", File.dirname(lib)) if File.directory?("#{root}/#{dir}")
    end
    notices = File.join(DEST,"licenses",spec.full_name)
    FileUtils.mkdir_p(notices)
    Dir.glob("#{root}/{LICENSE*,*-LICENSE*,BSDL,COPYING*,LICENCE*,NOTICE*,LEGAL*}", File::FNM_CASEFOLD).each do |path|
      FileUtils.cp(path, notices) if File.file?(path)
    end
    if name == "json" && spec.version.to_s == "3.3.2"
      %w[fpconv.c jeaiii-ltoa.h].each do |file|
        header = File.read("#{root}/ext/json/ext/vendor/#{file}").split("#include", 2).first
        File.write("#{notices}/#{file}.LICENSE", header)
      end
    end
    if name == "sqlite3"
      uint = File.read("#{SDK}/include/gruby/sqlite_uint.inc")
      File.write("#{notices}/SQLITE-UINT.LICENSE", "SQLite version-3.49.1 ext/misc/uint.c\n" + uint.split("*/", 2).first + "*/\n")
    end
    File.write("#{notices}/REVIEW.txt", "Check #{spec.full_name} license") if Dir.empty?(notices)
    original = {}
    if %w[nio4r io-console bootsnap prism rbs date bigdecimal msgpack json sqlite3 ffi nokogiri openssl].include?(name)
      Dir.glob(name == "nokogiri" ? "{ext,src,include,wasm,gumbo-parser}/**/*" : "{ext,src,include,wasm}/**/*", base: root).sort.each do |path|
        next unless File.file?(File.join(root, path))
        original[path] = Digest::SHA256.file(File.join(root, path)).hexdigest
      end
    end
    extensions = case name
    when "nokogiri" then nokogiri_readers(root, lib, archive, notices)
    when "bootsnap" then bootsnap_scanner(root, lib, archive)
    when "ffi" then ffi_calls(root, lib, archive, notices)
    when "sqlite3" then sqlite_memory(root, lib, archive)
    when "io-console" then console_output(root, lib, archive)
    when "bigdecimal" then decimal_ops(root, lib, archive)
    when "json" then json_generator(root, lib, archive)
    when "msgpack" then msgpack_writer(root, lib, archive)
    when "date" then date_calendar(root, lib, archive)
    when "rbs" then rbs_parser(root, lib, archive)
    when "prism" then prism_parser(root, lib, archive)
    when "nio4r" then nio_buffer(root, lib, archive)
    when "openssl" then openssl_subset(root, lib, archive)
    else spec.extensions
    end
    if !original.empty? && extensions != spec.extensions
      abort "changed extension targets for #{name}"
    end
    features = extensions.map { |ext| compile(root, name, ext) }
    if name == "sqlite3"
      header = Dir.glob("#{root}/ports/*/sqlite3/3.55.0/include/sqlite3.h").fetch(0)
      notice = File.read(header).split(/^\*{20,}/, 2).first
      File.write("#{notices}/SQLITE.LICENSE", "SQLite 3.55.0 (packaged engine)\n" + notice + "*/\n")
    end
    unless original.empty?
      original.each do |path, sha|
        abort "modified upstream file #{path}" unless Digest::SHA256.file(File.join(root, path)).hexdigest == sha
      end
      File.write("#{notices}/UPSTREAM.sha256", original.map { |path, sha| "#{sha}  #{path}\n" }.join)
      warn "Verified #{name} upstream sources: #{original.length} unchanged files"
    end
    gems[name] = {version: spec.version.to_s, sha: Digest::SHA256.file(archive).hexdigest, features: features}
    gems[name][:XMLLZMA] = @xml_lzma if name == "nokogiri"
  end
end
abort "no native extensions selected" if gems.empty?
File.write("#{DEST}/gruby-extension.json", JSON.pretty_generate(ABI: 1, Mode: "gem-sdk", Target: SDK_TARGET, SDK: SDK_DIGEST, Libc: SDK_LIBC, Ruby: RUBY_DESCRIPTION, RubyArch: CFG.fetch("arch"), Compiler: File.basename(Shellwords.split(ENV["CC"] || CFG["CC"]).first), Gems: gems))
