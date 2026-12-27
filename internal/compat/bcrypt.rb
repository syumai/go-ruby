require "go_services"
module BCrypt
  module Errors
    class InvalidHash < StandardError; end
    class InvalidCost < StandardError; end
  end
  module Engine
    MIN_COST = 4
    DEFAULT_COST = 12
    class << self
      attr_accessor :cost
    end
    self.cost = DEFAULT_COST
  end
  class Password < String
    attr_reader :cost, :salt, :version
    def self.create(secret, options = {})
      cost = Integer(options[:cost] || Engine.cost || Engine::DEFAULT_COST)
      raise Errors::InvalidCost unless (4..14).cover?(cost)
      result = GoServices.request(op: "password", action: "create", secret: [secret.to_s.b.byteslice(0, 72)].pack("m0"), cost: cost)
      new(result.fetch("hash"))
    end
    def initialize(hash)
      match = /\A\$(2[aby])\$(\d\d)\$[.\/a-zA-Z0-9]{53}\z/.match(hash)
      raise Errors::InvalidHash unless match && match[2].to_i.between?(4,14)
      super(hash)
      @version, @cost, @salt = match[1], match[2].to_i, hash[0,29]
    end
    def ==(secret)
      GoServices.request(op: "password", action: "compare", hash: to_s,
        secret: [secret.to_s.b.byteslice(0, 72)].pack("m0"))["valid"] == true
    end
    alias is_password? ==
  end
end
