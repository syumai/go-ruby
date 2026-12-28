
# Load before the application's vendor directories are added.
raise "unexpected native gems" unless GRUBY_NATIVE_GEMS.empty?
GRUBY_PUREGO = true
require "bcrypt"
require "sqlite3"
require "msgpack"
require "racc/parser"
raise "unexpected Racc backend" unless Racc::Parser.racc_runtime_type == "ruby"
