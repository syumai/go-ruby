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
    run(env, RbConfig.ruby, File.basename(ext), *args)
    File.open("Makefile", "a") do |file|
      file.puts 'puma_http11.o: override CPPFLAGS += -include gruby/puma.h' if name == "puma"
      file.puts 'cparse.o: override CPPFLAGS += -include gruby/racc.h' if name == "racc"
      file.puts <<~MAKE

        override INCFLAGS = -I"#{SDK}/include" -I. -I$(srcdir)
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
    File.open("Makefile", "a") { |f| f.puts "override CPPFLAGS += #{state}" }
    output = File.join(DEST, "modules", entry)
    abort "duplicate extension #{feature}" if File.exist?(output)
    FileUtils.mkdir_p(output)
    run("make", "-j4", "gruby-objects", "CFLAGS=#{CFG['CFLAGS']} -fPIC -Werror=implicit-function-declaration")
    cc = Shellwords.split(ENV["CC"] || CFG["CC"])
    run(*cc, "-fPIC", "-O2", state, "-I#{SDK}/include", "-DGRUBY_INIT=#{symbol}",
        "-DGRUBY_ENTRY=#{entry}", "-c", "#{SDK}/entry.c", "-o", "adapter.o")
    obj = "#{output}/module.o"
    inputs = Shellwords.split(objects) + ["adapter.o"]
    if RUBY_PLATFORM.include?("darwin")
      run("ld", "-r", "-exported_symbol", "_#{entry}", "-o", obj, *inputs)
    else
      run("ld", "-r", "-o", obj, *inputs)
      run("objcopy", "--keep-global-symbol=#{entry}", obj)
    end
    strict = RUBY_PLATFORM.include?("darwin") ? [] : ["-pthread", "-Wl,-z,defs"]
    libs = name == "nokogiri" ? ["-lxml2"] : []
    libs = ["-lsqlite3"] if name == "sqlite3"
    if %w[openssl ffi].include?(name)
      dep = name == "ffi" ? "libffi" : "libcrypto"
      libs = Shellwords.split(IO.popen(["pkg-config", "--libs", dep], &:read))
      abort "#{dep} required" unless $?.success?
    end
    run(*cc, "-shared", *strict, obj, *libs, "-o", "#{output}/module.so")
    {feature: feature, entry: entry}
  end
end

# This explicit profile compiles two unmodified functions from the pinned
# source gem. Avoid registering it as a complete lockfile replacement.
def nokogiri_readers(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == NOKOGIRI_SOURCE_SHA
    abort "native Nokogiri readers require the 1.20.0 source gem"
  end
  warn "Nokogiri native subset: XML/HTML4 memory readers, document XPath and HTML4 entities (system libxml2)"
  dir = File.join(root, "gruby")
  FileUtils.mkdir_p(dir)
  FileUtils.cp("#{SDK}/include/gruby/nokogiri.rb", "#{lib}/nokogiri.rb")
  File.open("#{dir}/readers.inc", "w") do |out|
    {"xml_document" => "noko_xml_document_s_read_memory",
     "html4_document" => "rb_html_document_s_read_memory"}.each do |file, method|
      source = File.read("#{root}/ext/nokogiri/#{file}.c")
      out.puts source[/^static VALUE\n#{method}\(.*?^\}/m] || abort("missing #{method}")
    end
  end
  xpath = File.read("#{root}/ext/nokogiri/xml_xpath_context.c")
  convert = xpath[/^static VALUE\n_noko_xml_xpath_context__xpath2ruby\(.*?^\}/m] or abort "missing XPath conversion"
  # The bridge frees the entire object, including its string and node set.
  convert.sub!("xmlFree(c_xpath_object->stringval);", "") or abort "missing XPath string cleanup"
  File.write("#{dir}/xpath.inc", convert)
  entity = File.read("#{root}/ext/nokogiri/html4_entity_lookup.c")
  File.write("#{dir}/entity.inc", entity.sub("#include <nokogiri.h>", ""))
  File.write("#{dir}/reader.c", "#include <gruby/nokogiri.h>\n")
  File.write("#{dir}/extconf.rb", <<~'RUBY')
    require "mkmf"
    if RUBY_PLATFORM.include?("darwin")
      sdk = IO.popen(["xcrun", "--show-sdk-path"], &:read).strip
      $CPPFLAGS << " -I#{sdk}/usr/include/libxml2"
    else
      pkg_config("libxml-2.0")
    end
    abort "libxml2 headers required" unless have_header("libxml/HTMLparser.h")
    create_makefile("gruby_nokogiri")
  RUBY
  ["gruby/extconf.rb"]
end

def bootsnap_scanner(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == BOOTSNAP_SOURCE_SHA
    abort "native Bootsnap scanner requires the 1.27.1 source gem"
  end
  warn "Bootsnap native subset: guest load path cache, no ISeq or YAML compilation"
  dir = File.join(root, "gruby")
  FileUtils.mkdir_p(dir)
  source = File.read("#{root}/ext/bootsnap/bootsnap.c")
  scan = source[/^static VALUE\nbs_rb_scan_dir\(.*?^\}/m] or abort "missing Bootsnap scanner"
  scan.sub!("Check_Type(abspath, T_STRING);", "Check_Type(abspath, T_ARRAY);")
  scan.sub!(/^    DIR \*dirp.*?(?=^        if \(entry->d_type == DT_DIR\))/m, <<~C) or abort "missing directory loop"
    struct g_dir_entry item, *entry = &item;
    for (long i = 0; i < RARRAY_LEN(abspath); ++i) {
      g_guest_entry(entry, rb_ary_entry(abspath, i));
      if (entry->d_name[0] == '.') continue;
  C
  scan.sub!(/^    if \(errno\).*?(?=^    return result;)/m, "") or abort "missing directory cleanup"
  hashing = source[/^static uint64_t\nfnv1a_64_iter\(.*?^fnv1a_64_str\(.*?^\}/m] or abort "missing Bootsnap hashing"
  paths = source[/^static void\nbs_cache_path\(.*?^\}/m] or abort "missing Bootsnap paths"
  File.write("#{dir}/scan.h", [scan, hashing, paths].join("\n"))
  File.write("#{dir}/bridge.c", "#include <gruby/bootsnap.h>\n")
  File.write("#{dir}/extconf.rb", "require 'mkmf'\ncreate_makefile('gruby_bootsnap')\n")
  FileUtils.cp("#{SDK}/include/gruby/bootsnap.rb", "#{lib}/bootsnap/bootsnap.rb")
  %w[load_path_cache load_path_cache/path_scanner].each do |part|
    path = "#{lib}/bootsnap/#{part}.rb"
    File.write(path, File.read(path).sub("darwin|linux", "wasi|darwin|linux"))
  end
  store = "#{lib}/bootsnap/load_path_cache/store.rb"
  File.write(store, File.read(store).sub(/^Bootsnap::ExplicitRequire.*msgpack.*$/, 'require "msgpack"'))
  File.write("#{lib}/bootsnap.rb", "require 'rubygems'\n" + File.read("#{lib}/bootsnap.rb"))
  ["gruby/extconf.rb"]
end

def ffi_calls(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == FFI_SOURCE_SHA
    abort "native FFI requires the 1.17.4 source gem"
  end
  warn "FFI native subset: fixed libc signatures only, system libffi"
  dir = File.join(root, "gruby")
  FileUtils.mkdir_p(dir)
  header = File.read("#{root}/ext/ffi_c/Call.h")
  source = File.read("#{root}/ext/ffi_c/Call.c")
  params = source[/^VALUE\nrbffi_SetupCallParams\(.*?^\}/m] or abort "missing FFI argument converter"
  params.sub!(/^        if \(unlikely\(paramType->nativeType == NATIVE_MAPPED.*?^        \}/m, "")
  cases = %w[INT32 ULONG STRING].map do |type|
    params[/^            case NATIVE_#{type}:.*?^                break;/m] || abort("missing FFI #{type}")
  end
  params.sub!(/^            case NATIVE_INT8:.*?(?=^            default:)/m) { cases.join("\n") + "\n" }
  File.open("#{dir}/call.h", "w") do |out|
    out.puts header[/^typedef union \{.*?^\} FFIStorage;/m] || abort("missing FFI storage")
    out.puts header[/^typedef struct rbffi_blocking_call \{.*?^\} rbffi_blocking_call_t;/m] || abort("missing FFI call")
    out.puts params
    out.puts source[/^static void \*\ncall_blocking_function\(.*?^\}/m] || abort("missing FFI dispatch")
  end
  File.write("#{dir}/bridge.c", "#include <gruby/ffi_call.h>\n")
  File.write("#{dir}/extconf.rb", <<~'RUBY')
    require "mkmf"
    flags = pkg_config("libffi") or abort "libffi with pkg-config required"
    $CPPFLAGS << " " << flags.first
    create_makefile("gruby_ffi")
  RUBY
  FileUtils.cp("#{SDK}/include/gruby/ffi.rb", "#{lib}/ffi.rb")
  path = "#{lib}/ffi/library.rb"
  library = File.read(path).sub("require 'ffi/dynamic_library'", "")
  library.sub!(/^    FlagsMap = .*?^    end$/m, "") or abort "missing library flags"
  File.write(path, library)
  ["gruby/extconf.rb"]
end

def sqlite_memory(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == SQLITE_SOURCE_SHA
    abort "native SQLite requires the 2.12.0 source gem"
  end
  warn "SQLite native subset: memory databases with system SQLite, files use Wasm"
  dir = File.join(root, "gruby")
  FileUtils.mkdir_p(dir)
  {"database" => %w[rb_sqlite3_open_v2 changes total_changes last_insert_row_id transaction_active_p errmsg errcode_ set_busy_timeout],
   "statement" => %w[prepare sqlite3_rb_close step bind_param reset_bang clear_bindings_bang done_p column_count column_name column_decltype bind_parameter_count]}.each do |part, names|
    src = File.read("#{root}/ext/sqlite3/#{part}.c")
    File.open("#{dir}/#{part}_ops.h", "w") do |out|
      names.each do |fn|
        out.puts src[/^static VALUE\n#{fn}\(.*?^\}/m] || abort("missing SQLite #{fn}")
      end
    end
  end
  File.write("#{dir}/bridge.c", "#include <gruby/sqlite.h>\n")
  File.write("#{dir}/extconf.rb", "require 'mkmf'\ncreate_makefile('gruby_sqlite')\n")
  File.open("#{lib}/sqlite3.rb", "a") { |f| f.puts "\n", File.read("#{SDK}/include/gruby/sqlite.rb") }
  ["gruby/extconf.rb"]
end

def console_output(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == CONSOLE_SOURCE_SHA
    abort "native console output requires the 0.9.6 source gem"
  end
  warn "io-console native subset: ANSI output via guest IO, no terminal descriptors"
  dir = File.join(root, "gruby")
  FileUtils.mkdir_p(dir)
  source = File.read("#{root}/ext/io/console/console.c")
  names = %w[hide_cursor show_cursor goto goto_column erase_line erase_screen
             cursor_up cursor_down cursor_left cursor_right scroll_forward scroll_backward clear_screen cursor_set]
  File.open("#{dir}/terminal.h", "w") do |out|
    out.puts source[/^#define CSI [^\n]+/] || abort("missing CSI")
    mode = source[/^mode_in_range\(.*?^\}/m] || abort("missing erase modes")
    mode.sub!(/"wrong %s mode: .*?, modename, val/, '"wrong %s mode", modename')
    out.puts "static int", mode
    %w[scroll cursor_visibility move].concat(names).each do |name|
      method = source.scan(/^static VALUE\nconsole_#{name}\(.*?^\}/m).last or abort "missing #{name}"
      out.puts method
    end
    out.puts 'void Init_gruby_console(void) { VALUE io = rb_define_class("IO", rb_cObject);'
    names.each do |name|
      argc = %w[hide_cursor show_cursor clear_screen].include?(name) ? 0 : (name == "goto" ? 2 : 1)
      out.puts %Q{g_define(io, "#{name == "cursor_set" ? "cursor=" : name}", (g_func)console_#{name}, #{argc}, 4);}
    end
    out.puts "}"
  end
  File.write("#{dir}/bridge.c", "#include <gruby/console.h>\n")
  File.write("#{dir}/extconf.rb", "require 'mkmf'\ncreate_makefile('gruby_console')\n")
  File.write("#{lib}/io/console.rb", <<~RUBY)
    require "gruby_console"
    class IO
      public #{names.map { |n| n == "cursor_set" ? ":cursor=" : ":" + n }.join(", ")}
      def self.console = nil
    end
  RUBY
  ["gruby/extconf.rb"]
end

def decimal_ops(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == DECIMAL_SOURCE_SHA
    abort "native BigDecimal requires the 4.1.4 source gem"
  end
  warn "BigDecimal native subset: finite comparison and exact multiplication"
  dir = File.join(root, "gruby")
  FileUtils.mkdir_p(dir)
  header = File.read("#{root}/ext/bigdecimal/bigdecimal.h")
  source = File.read("#{root}/ext/bigdecimal/bigdecimal.c")
  File.open("#{dir}/real.h", "w") do |out|
    out.puts header.lines.grep(/^#define (?:DECDIG|DECDIG_DBL|BIGDECIMAL_BASE|BIGDECIMAL_COMPONENT_FIGURES|VP_SIGN_\w+) /)
    out.puts header[/^typedef struct \{\n    size_t MaxPrec.*?^\} Real;/m] || abort("missing Real")
    out.puts header[/^#define VpGetSign.*?^#define VpIsOne[^\n]+/m] || abort("missing sign macros")
    out.puts source.lines.grep(/^#define (?:VPMULT_BATCH_SIZE|NTT_MULTIPLICATION_THRESHOLD) /)
  end
  File.open("#{dir}/decimal_ops.h", "w") do |out|
    %w[VpNmlz VpComp VpMult].each do |fn|
      out.puts source[/^(?:static|VP_EXPORT) (?:int|size_t)\n#{fn}\(.*?^\}/m] || abort("missing #{fn}")
    end
  end
  File.write("#{dir}/bridge.c", "#include <gruby/bigdecimal.h>\n")
  File.write("#{dir}/extconf.rb", "require 'mkmf'\ncreate_makefile('gruby_bigdecimal')\n")
  File.open("#{lib}/bigdecimal.rb", "a") { |f| f.puts "\n", File.read("#{SDK}/include/gruby/bigdecimal.rb") }
  ["gruby/extconf.rb"]
end

def json_generator(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == JSON_SOURCE_SHA
    abort "native JSON generator requires the 3.3.2 source gem"
  end
  warn "JSON native subset: default UTF-8 generation, with Wasm parser"
  dir = File.join(root, "gruby")
  FileUtils.mkdir_p(dir)
  src = File.read("#{root}/ext/json/ext/generator/generator.c")
  base = "#{root}/ext/json/ext"
  FileUtils.cp("#{base}/vendor/fpconv.c", "#{dir}/fpconv.h")
  FileUtils.cp("#{base}/vendor/jeaiii-ltoa.h", dir)
  buffer = File.read("#{base}/fbuffer/fbuffer.h")
  File.open("#{dir}/numbers.h", "w") do |out|
    out.puts buffer[/^static inline char \*fbuffer_cursor.*?^static void fbuffer_append_len.*?^\}/m] || abort("missing integer conversion")
    %w[fixnum float].each do |type|
      out.puts src[/^static void generate_json_#{type}\([^;\n]+\n\{.*?^\}/m] || abort("missing number writer")
    end
  end
  File.open("#{dir}/escape.h", "w") do |out|
    out.puts src[/^typedef struct _search_state.*?^static const unsigned char escape_table_basic.*?^\};/m] || abort("missing JSON escape table")
    out.puts src[/^static inline unsigned char search_escape_basic\(.*?^static inline void convert_UTF8_to_JSON.*?^\}/m] || abort("missing JSON string writers")
  end
  File.open("#{dir}/containers.h", "w") do |out|
    out.puts src[/^struct hash_foreach_arg \{.*?^\};/m] || abort("missing JSON hash context")
    out.puts '#define json_inspect_hash_with_mixed_keys(arg) rb_raise(rb_eArgError, "mixed JSON keys")'
    out.puts src[/^static int\njson_object_i\(.*?^static void generate_json_array\(.*?^\}/m] || abort("missing JSON container writers")
    out.puts src[/^static void generate_json_null\([^;\n]+\n\{.*?^static void generate_json_true\(.*?^\}/m] || abort("missing JSON literal writers")
  end
  File.write("#{dir}/bridge.c", "#include <gruby/json.h>\n")
  File.write("#{dir}/extconf.rb", "require 'mkmf'\ncreate_makefile('gruby_json')\n")
  File.open("#{lib}/json.rb", "a") { |f| f.puts "\n", File.read("#{SDK}/include/gruby/json.rb") }
  ["gruby/extconf.rb"]
end

def msgpack_writer(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == MSGPACK_SOURCE_SHA
    abort "native MessagePack writer requires the 1.8.8 source gem"
  end
  warn "MessagePack native subset: packer, with Wasm unpacker"
  dir = File.join(root, "gruby")
  FileUtils.mkdir_p(dir)
  src = File.join(root, "ext/msgpack")
  FileUtils.cp(Dir.glob("#{src}/sysdep*.h"), dir)
  header = File.read("#{src}/packer.h")
  source = File.read("#{src}/packer.c")
  File.open("#{dir}/writers.h", "w") do |out|
    out.puts header[/^static inline void msgpack_packer_write_nil.*?(?=^static inline void msgpack_packer_write_ext\()/m] || abort("missing packer primitives")
    out.puts source[/^void msgpack_packer_write_array_value.*?^void msgpack_packer_write_hash_value.*?^\}/m] || abort("missing container writers")
  end
  File.write("#{dir}/bridge.c", "#include <gruby/msgpack.h>\n")
  File.write("#{dir}/extconf.rb", "require 'mkmf'\ncreate_makefile('gruby_msgpack')\n")
  File.open("#{lib}/msgpack.rb", "a") { |f| f.puts "\n", File.read("#{SDK}/include/gruby/msgpack.rb") }
  ["gruby/extconf.rb"]
end

def date_calendar(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == DATE_SOURCE_SHA
    abort "native date calendar requires the 3.7.1 source gem"
  end
  warn "date native subset: calendar validation, other operations use Wasm date_core"
  dir = File.join(root, "gruby")
  FileUtils.mkdir_p(dir)
  source = File.read("#{root}/ext/date/date_core.c")
  File.open("#{dir}/calendar.h", "w") do |out|
    out.puts source[/^#define NDIV.*?^#define MOD[^\n]*/m] || abort("missing date macros")
    out.puts source[/^#define ITALY[^\n]*/] || abort("missing calendar reform date")
    out.puts source[/^static int c_valid_civil_p\(int,.*?^c_valid_commercial_p\(int y,.*?^\}/m] || abort("missing date functions")
  end
  File.write("#{dir}/bridge.c", "#include <gruby/date.h>\n")
  File.write("#{dir}/extconf.rb", "require 'mkmf'\ncreate_makefile('gruby_date')\n")
  File.open("#{lib}/date.rb", "a") { |f| f.puts "\n", File.read("#{SDK}/include/gruby/date.rb") }
  ["gruby/extconf.rb"]
end

def rbs_parser(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == RBS_SOURCE_SHA
    abort "native RBS parser requires the 4.4.1 source gem"
  end
  warn "RBS native subset: C parser and upstream JRuby deserializer"
  dir = File.join(root, "gruby")
  FileUtils.mkdir_p(dir)
  FileUtils.cp(Dir.glob("#{root}/src/{,util/}*.c"), dir)
  wrapper = File.read("#{root}/wasm/rbs_wasm.c")
  wrapper.gsub!(/__attribute__\(\(export_name\("\w+"\)\)\)/, "")
  wrapper.sub!("static char *result_buffer = NULL;", "") or abort "missing RBS buffer"
  wrapper.sub!("static int32_t result_length = 0;", "") or abort "missing RBS length"
  File.write("#{dir}/rbs_wasm.h", wrapper)
  File.write("#{dir}/bridge.c", "#include <gruby/rbs.h>\n")
  File.write("#{dir}/extconf.rb", <<~'RUBY')
    require "mkmf"
    $CPPFLAGS << " -I../include"
    create_makefile("gruby_rbs")
  RUBY
  loader = File.read("#{lib}/rbs.rb")
  loader.sub!(/^if RUBY_ENGINE == "jruby".*?^end$/m, "require 'rbs/wasm/location'\nrequire 'rbs/wasm/parser'") or abort "missing RBS loader"
  File.write("#{lib}/rbs.rb", loader)
  FileUtils.cp("#{SDK}/include/gruby/rbs.rb", "#{lib}/rbs/wasm/runtime.rb")
  ["gruby/extconf.rb"]
end

def prism_parser(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == PRISM_SOURCE_SHA
    abort "native Prism parser requires the 2.3.0 source gem"
  end
  warn "Prism native subset: libprism and the upstream Ruby deserializer"
  dir = File.join(root, "gruby")
  FileUtils.mkdir_p(dir)
  FileUtils.cp(Dir.glob("#{root}/src/*.c"), dir)
  File.write("#{dir}/bridge.c", "#include <gruby/prism.h>\n")
  File.write("#{dir}/extconf.rb", <<~'RUBY')
    require "mkmf"
    $CPPFLAGS << " -I../include"
    create_makefile("gruby_prism")
  RUBY
  loader = File.read("#{lib}/prism.rb")
  loader.sub!(/^# This is a Ruby implementation of the prism parser.*\z/m, "") or abort "missing Prism loader"
  File.write("#{lib}/prism.rb", loader + File.read("#{SDK}/include/gruby/prism.rb"))
  ["gruby/extconf.rb"]
end

def nio_buffer(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == NIO_SOURCE_SHA
    abort "native NIO buffer requires the 2.8.1 source gem"
  end
  warn "nio4r native subset: ByteBuffer with Ruby selector, no host descriptors"
  dir = File.join(root, "gruby")
  FileUtils.mkdir_p(dir)
  source = File.read("#{root}/ext/nio4r/bytebuffer.c")
  # Keep the upstream in-memory operations. No host file descriptors or
  # heap pointers may cross the guest boundary.
  init = source[/^void Init_NIO_ByteBuffer.*?^\}/m] or abort "missing NIO init"
  init = init.lines.reject { |l| l.match?(/rb_include_module|"(inspect|each)"/) }.join
  init.gsub!(/"(read_from|write_to)"/, '"__native_\1"')
  body = source[/^static VALUE NIO_ByteBuffer_initialize\([^\n]+\n\{.*\z/m] or abort "missing NIO methods"
  # Keep the upstream position and overflow checks. Replace only the
  # descriptor operations with bounded input and guest write counts.
  body.gsub!(/^    io = rb_convert_type.*?^    io_set_nonblock\(io\);/m, "")
  body.sub!(/^    bytes_read = read.*?(?=^    buffer->position)/m, <<~C) or abort "missing NIO read"
    Check_Type(io, T_STRING);
    bytes_read = RSTRING_LEN(io);
    if (bytes_read > nbytes) rb_raise(rb_eArgError, "oversized read");
    memcpy(buffer->buffer + buffer->position, RSTRING_PTR(io), (size_t)bytes_read);
  C
  body.sub!(/^    bytes_written = write.*?(?=^    buffer->position)/m, <<~C) or abort "missing NIO write"
    if (NIL_P(io)) return rb_str_new(buffer->buffer + buffer->position, nbytes);
    bytes_written = NUM2LONG(io);
    if (bytes_written < 0 || bytes_written > nbytes) {
        rb_raise(rb_eArgError, "invalid write count");
    }
  C
  body.sub!(/^static VALUE NIO_ByteBuffer_each.*\z/m, "")
  body.sub!("buffer->buffer = xmalloc(buffer->capacity);", "") or abort "missing buffer allocation"
  body.sub!("requested_capacity = NUM2INT(capacity);", <<~C)
    if (NUM2LONG(capacity) > GRUBY_NIO_MAX || NUM2LONG(capacity) < 0)
        rb_raise(rb_eArgError, "capacity outside SDK range");
    requested_capacity = NUM2INT(capacity);
  C
  File.write("#{dir}/buffer.c", [
    "#include <gruby/nio4r.h>", source[/^static VALUE mNIO.*?(?=^\/\* Allocator)/m],
    "static VALUE NIO_ByteBuffer_clear(VALUE self);", body, init
  ].join("\n"))
  File.write("#{dir}/extconf.rb", "require 'mkmf'\ncreate_makefile('NIO_ByteBuffer')\n")
  loader = File.read("#{lib}/nio.rb")
  loader.sub!(/^if NIO.pure\?.*\z/m, <<~RUBY) or abort "missing NIO loader"
    require "nio/monitor"
    require "nio/selector"
    require "gruby_extension"
    class NIO::ByteBuffer < GrubyExtension::Data; end
    require "NIO_ByteBuffer"
    class NIO::ByteBuffer
      include Enumerable
      def read_from(io)
        return __native_read_from("".b) if remaining.zero?
        data = io.to_io.read_nonblock(remaining, exception: false)
        data.nil? || data == :wait_readable ? 0 : __native_read_from(data)
      end
      def write_to(io)
        bytes = __native_write_to(nil)
        count = io.to_io.write_nonblock(bytes, exception: false)
        count == :wait_writable ? 0 : __native_write_to(Integer(count))
      end
      private :__native_read_from, :__native_write_to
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
  ["gruby/extconf.rb"]
end

def openssl_subset(root, lib, archive)
  unless Digest::SHA256.file(archive).hexdigest == OPENSSL_SOURCE_SHA
    abort "native OpenSSL subset requires the 4.1.0 source gem"
  end
  warn "OpenSSL native subset: KDF, HMAC, AES, random bytes and fixed length comparison (system libcrypto)"
  dir = File.join(root, "gruby")
  FileUtils.mkdir_p(dir)
  FileUtils.cp("#{SDK}/include/gruby/openssl.rb", "#{lib}/openssl.rb")
  File.write("#{dir}/ossl.h", "#include <gruby/openssl.h>\n")
  File.open("#{dir}/loader.c", "w") do |out|
    out.puts File.read("#{root}/ext/openssl/ossl_kdf.c")
    {"ossl" => "ossl_crypto_fixed_length_secure_compare", "ossl_rand" => "ossl_rand_bytes"}.each do |file, method|
      source = File.read("#{root}/ext/openssl/#{file}.c")
      out.puts source[/^static VALUE\n#{method}\(.*?^\}/m] || abort("missing #{method}")
    end
    source = File.read("#{root}/ext/openssl/ossl_hmac.c")
    %w[initialize update digest].each do |method|
      out.puts source[/^static VALUE\nossl_hmac_#{method}\(.*?^\}/m] || abort("missing HMAC #{method}")
    end
    out.puts '#include <gruby/openssl_cipher.h>'
    source = File.read("#{root}/ext/openssl/ossl_cipher.c")
    # SDK VALUE is a pointer. The upstream IV length round-trips through void *.
    source.sub!("(int)(VALUE)EVP_CIPHER_CTX_get_app_data", "(int)(intptr_t)EVP_CIPHER_CTX_get_app_data")
    %w[initialize init update_long set_key set_iv set_auth_data set_auth_tag get_auth_tag update final].each do |method|
      out.puts source[/^static (?:VALUE|int)\nossl_cipher_#{method}\(.*?^\}/m] || abort("missing cipher #{method}")
    end
    out.puts '#include <gruby/openssl_init.h>'
  end
  File.write("#{dir}/extconf.rb", <<~'RUBY')
    require "mkmf"
    abort "libcrypto with pkg-config required" unless pkg_config("libcrypto")
    create_makefile("gruby_openssl")
  RUBY
  ["gruby/extconf.rb"]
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
    File.write("#{notices}/REVIEW.txt", "Check #{spec.full_name} license") if Dir.empty?(notices)
    extensions = case name
    when "nokogiri" then nokogiri_readers(root, lib, archive)
    when "bootsnap" then bootsnap_scanner(root, lib, archive)
    when "ffi" then ffi_calls(root, lib, archive)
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
    features = extensions.map { |ext| compile(root, name, ext) }
    gems[name] = {version: spec.version.to_s, sha: Digest::SHA256.file(archive).hexdigest, features: features}
  end
end
abort "no native extensions selected" if gems.empty?
File.write("#{DEST}/gruby-extension.json", JSON.pretty_generate(ABI: 1, Mode: "gem-sdk", Target: SDK_TARGET, SDK: SDK_DIGEST, Libc: SDK_LIBC, Ruby: RUBY_DESCRIPTION, RubyArch: CFG.fetch("arch"), Compiler: File.basename(Shellwords.split(ENV["CC"] || CFG["CC"]).first), Gems: gems))
