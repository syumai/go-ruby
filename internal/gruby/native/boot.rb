root = __dir__
stdlib = Dir["#{root}/lib/ruby/*"].fetch(0)
arch = Dir["#{stdlib}/*/rbconfig.rb"].fetch(0)
$LOAD_PATH.replace(["#{root}/shared", *Dir["#{root}/gems/*/lib"], stdlib, File.dirname(arch)])
ENV["GEM_PATH"] = ENV["GEM_HOME"] = root
require "rubygems"
require_relative "versions"
entry = File.absolute_path(ARGV.shift)
$0 = entry
unless ENV.delete("GRUBY_RACK") == "1"
  load entry
  exit
end
require "json"
paths = JSON.parse(ENV.delete("GRUBY_PATHS"))
$LOAD_PATH.unshift(*paths.flat_map { |p| Dir[File.expand_path(p.delete_prefix("/"))] })
require_relative "bridge"
input, output = IO.new(3, "r"), IO.new(4, "w")
output.sync = true
GoRack.boot(entry)
output.puts "ready"
input.each_line do |line|
  begin
    output.puts GoRack.call(line.chomp)
  rescue StandardError => e
    warn e.full_message
    output.puts "error"
  end
end
