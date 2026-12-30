require "bootsnap"
$LOAD_PATH.unshift(__dir__)
Bootsnap.setup(cache_dir: "/tmp/bootsnap", compile_cache_iseq: false, compile_cache_yaml: false)
raise unless Bootsnap::LoadPathCache.enabled?
raise unless require("nested/cache_fixture") && defined?(CacheFixture)
raise if require("nested/cache_fixture")
Bootsnap.unload_cache!
puts "ok require"
