require "stringio"
require "nio/version"
require "nio/monitor"
require "nio/bytebuffer"
require "nio/selector"
module NIO
  ENGINE = "ruby"
  def self.engine = ENGINE
  def self.pure?(*) = true
end
