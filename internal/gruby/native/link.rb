require "rbconfig"
require "fileutils"
require "json"
require "shellwords"
require "tmpdir"

dest, notices, mode, *packages = ARGV
cfg = RbConfig::CONFIG
stdlib = File.join(dest, "lib/ruby", cfg["ruby_version"])
FileUtils.mkdir_p(stdlib)
FileUtils.cp_r(cfg["rubylibdir"] + "/.", stdlib)
arch = File.join(stdlib, cfg["arch"])
FileUtils.cp_r(cfg["archdir"], arch) unless File.directory?(arch)
Dir.glob("#{stdlib}/**/*.dSYM").each { |path| FileUtils.rm_rf(path) }
gems = {}
objects = []
flags = []
init = []
FileUtils.mkdir_p("#{dest}/bin")
FileUtils.mkdir_p("#{notices}/native")
File.open("#{notices}/extensions.lock","w") do |lock|
  packages.each do |pkg|
    info = JSON.parse(File.read("#{pkg}/gruby-extension.json"))
    abort "incompatible native CRuby package #{pkg}" unless info["Target"] == RUBY_DESCRIPTION
    info.fetch("Gems").each do |name, gem|
      abort "duplicate gem #{name}" if gems.key?(name)
      version = gems[name] = gem.fetch("version")
      id = "#{name}-#{version}"
      FileUtils.mkdir_p("#{dest}/specifications")
      spec = File.absolute_path("#{dest}/specifications/#{id}.gemspec")
      FileUtils.cp("#{pkg}/specifications/#{id}.gemspec", spec)
      marker = Gem::Specification.load(spec).gem_build_complete_path
      FileUtils.mkdir_p(File.dirname(marker))
      FileUtils.touch(marker)
      FileUtils.mkdir_p("#{dest}/gems")
      FileUtils.cp_r("#{pkg}/gems/#{id}", "#{dest}/gems/")
      FileUtils.cp_r("#{pkg}/licenses/#{id}", "#{notices}/native/")
      gem.fetch("features").each do |ext|
        feature, symbol = ext.values_at("feature", "symbol")
        abort "invalid native feature" unless feature.match?(%r{\A(?:[\w.-]+/)*\w+\z}) && !feature.include?("..") && symbol == "Init_#{File.basename(feature)}"
        lock.puts [name, version, gem.fetch("sha"), mode, feature].join(" ")
        # Never fall back to the stdlib version of a selected extension.
        shared = feature + "." + cfg["DLEXT"]
        FileUtils.rm_f("#{arch}/#{shared}")
        if mode == "link"
          objects << "#{pkg}/objects/#{symbol}.o"
          flags.concat(ext.fetch("flags"))
          init << "extern void #{symbol}(void); ruby_init_ext(\"#{feature}.so\", #{symbol});"
        else
          FileUtils.mkdir_p(File.dirname("#{dest}/shared/#{shared}"))
          FileUtils.cp("#{pkg}/shared/#{shared}", "#{dest}/shared/#{shared}")
        end
      end
    end
  end
end
File.write("#{notices}/native/runtime.txt", "#{RUBY_DESCRIPTION}\nGRUBYNATIVE=#{mode}\n")
File.write("#{dest}/versions.rb", "GRUBY_NATIVE_GEMS = #{gems.inspect}.freeze\nGRUBY_NATIVE_MODE = #{mode.inspect}.freeze\n")
exe = "#{dest}/bin/ruby"
if mode == "load"
  FileUtils.cp(RbConfig.ruby, exe)
else
  archive = File.join(cfg["libdir"], cfg["LIBRUBY_A"])
  abort "install a static CRuby development build with #{archive}" unless File.file?(archive)
  Dir.mktmpdir do |tmp|
    src = "#{tmp}/main.c"
    File.write(src, <<~C)
      #include <ruby.h>
      #include <locale.h>
      void ruby_init_ext(const char *, void (*)(void));
      void Init_ext(void) {
        #{init.join("\n")}
      }
      int main(int argc, char **argv) {
        setlocale(LC_CTYPE, "");
        ruby_sysinit(&argc, &argv);
        RUBY_INIT_STACK;
        ruby_init();
        return ruby_run_node(ruby_options(argc, argv));
      }
    C
    export = RUBY_PLATFORM.include?("darwin") ? "-Wl,-export_dynamic" : "-rdynamic"
    libs = Shellwords.split(cfg["LIBRUBYARG_STATIC"]).reject { |lib| lib.start_with?("-lruby") }
    flags.uniq! if RUBY_PLATFORM.include?("darwin") && flags.all? { |flag| flag.start_with?("-l", "-L") }
    system(*Shellwords.split(cfg["CC"]), "-I#{cfg['rubyhdrdir']}", "-I#{cfg['rubyarchhdrdir']}",
           export, src, *objects, archive, *flags, *libs, "-o", exe, exception: true)
  end
end
