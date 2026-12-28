require "go_services"

module MessagePack
  class MalformedFormatError < StandardError; end
  def self.pack(value, io = nil)
    reply = GoServices.request(op: "msgpack", action: "pack", payload: JSON.generate(value))
    raise TypeError, reply["error"] if reply["error"]
    bytes = reply.fetch("data").unpack1("m0")
    return bytes unless io
    io.write(bytes)
    io
  end

  def self.unpack(bytes, symbolize_keys: false)
    bytes = bytes.read if bytes.respond_to?(:read)
    reply = GoServices.request(op: "msgpack", action: "unpack", payload: [bytes].pack("m0"))
    raise MalformedFormatError, reply["error"] if reply["error"]
    value = reply.fetch("value")
    symbolize_keys ? JSON.parse(JSON.generate(value), symbolize_names: true) : value
  end

  class << self
    alias dump pack
    alias load unpack
  end

  module Serializable
    def to_msgpack(io = nil) = MessagePack.pack(self, io)
  end
end

[NilClass, TrueClass, FalseClass, Integer, Float, String, Symbol, Array, Hash].each do |klass|
  klass.include MessagePack::Serializable
end
