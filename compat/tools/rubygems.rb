$LOAD_PATH.unshift(*Dir["/vendor/*/lib"])
require "rubygems"
require "test/unit"

abort "unexpected RubyGems #{Gem::VERSION}" unless Gem::VERSION == "4.1.4"
Test::Unit::AutoRunner.need_auto_run = false
ARGV.shift(ARGV.length).each { |file| require file }
exit(Test::Unit::AutoRunner.run(false, nil, ["--no-use-color"]) ? 0 : 1)
