$LOAD_PATH.unshift(*Dir["/vendor/*/lib"])
ENV["HOME"] = "/tmp"
require "bundler"
require "rubygems/vendor/uri/lib/uri"
require "rspec/core"
require "rspec/expectations"
require "rspec/mocks"
require "/spec/bundler/support/builders"

abort "unexpected Bundler #{Bundler::VERSION}" unless Bundler::VERSION == "4.1.4"
RSpec.configure do |config|
  config.include Spec::Builders
  config.include Spec::Helpers
end

# Recreate the upstream checkout layout in guest memory. Specs that read
# implementation files must see the embedded libraries under test.
extend Spec::Path
File.symlink(File.dirname(Gem.method(:ruby).source_location.first), source_lib_dir)
Dir.chdir(git_root)
exit RSpec::Core::Runner.run(ARGV)
