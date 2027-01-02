# Loaded after frozen Bundler activation in a packaged Rails application.
# Bootsnap loads its native cache even when setup is disabled. Embedded
# application inputs are immutable and don't need a writable compile cache.
native = defined?(GRUBY_NATIVE_GEMS) ? GRUBY_NATIVE_GEMS : {}
if (spec = Gem.loaded_specs["bootsnap"]) && !native.key?("bootsnap")
  ENV["DISABLE_BOOTSNAP"] ||= "1"
  if ENV["DISABLE_BOOTSNAP"] == "1"
    $LOADED_FEATURES << File.join(spec.full_gem_path, "lib/bootsnap/setup.rb")
  end
end

# Bundler places gem paths ahead of the standard library. Resolve WASI
# adapters first when a native implementation wasn't supplied.
%w[openssl nokogiri rails-html-sanitizer].each do |name|
  require_relative name if Gem.loaded_specs.key?(name) && !native.key?(name)
end
if Gem.loaded_specs.key?("ruby-vips") && !native.key?("ffi")
  $LOAD_PATH.unshift(File.join(__dir__, "gruby_rails"))
end
ENV["NIO4R_PURE"] ||= "true" if Gem.loaded_specs.key?("nio4r") && !native.key?("nio4r")
