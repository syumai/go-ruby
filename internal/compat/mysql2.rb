require "sql_connection"
module Mysql2
  class Error < StandardError; end
  class Result < GoSQL::Result; end
  class Statement
    def initialize(client, sql)
      @client, @sql = client, sql
    end
    def execute(*args)
      raise Error, "statement closed" unless @client
      @client.send(:run, @sql, args)
    end
    def close = @client = nil
  end
  class Client < GoSQL::Connection
    attr_reader :affected_rows, :last_id
    def initialize(options = {})
      super("mysql2", Error)
    end
    def query(sql) = run(sql, [])
    def prepare(sql) = Statement.new(self, sql)
    private
    def run(sql, args)
      reply = execute(sql, args)
      @affected_rows, @last_id = reply.values_at("affected", "last_id")
      Result.new(reply) unless reply.fetch("fields").empty?
    end
  end
end
