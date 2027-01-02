$LOAD_PATH.unshift(*Dir['/vendor/*/lib'])
require 'rubygems'
abort "not Wasm" unless RUBY_PLATFORM == "wasm64-wasi"
if ARGV.shift == 'minitest'
  ENV["MT_CPU"] = "0"
  require "/murmurhash3/test/test_murmur.rb"
  abort "missing native MurmurHash3" unless defined?(MurmurHash3::Native32)
else
  require "test/unit"
  Test::Unit::AutoRunner.need_auto_run = false
  Dir["/*/test/*.rb"].reject { |f| f.start_with?("/murmurhash3/") }.each { |f| require f }
  abort "missing native Levenshtein" unless Levenshtein.respond_to?(:distance_fast)
  exit(Test::Unit::AutoRunner.run(false, nil, ["--no-use-color"]) ? 0 : 1)
end
