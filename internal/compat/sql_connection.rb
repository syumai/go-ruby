require "go_services"
module GoSQL
  class Connection
    def initialize(driver, error)
      @driver, @error = driver, error
      @id = call("connect").fetch("id")
    end
    def close
      call("close") if @id
      @id = nil
    end
    def closed? = @id.nil?
    private
    def call(action, sql = "", args = [])
      # IO#read(length) returns binary strings even for UTF-8 text.
      args = args.map do |arg|
        next arg unless arg.is_a?(String)
        text = arg.b.force_encoding(Encoding::UTF_8)
        raise @error, "expected UTF-8 SQL parameter" unless text.valid_encoding?
        text
      end
      reply = GoServices.request(op: "sql", action: action, driver: @driver, id: @id || 0, sql: sql, args: args)
      raise @error, reply["error"] if reply["error"]
      reply
    end
    def execute(sql, args)
      raise @error, "connection closed" if closed?
      query = sql.match?(/\A\s*(?:select|show|explain|describe|with|values|table)\b|\breturning\b/i)
      call(query ? "query" : "exec", sql, args)
    end
  end
  class Result
    include Enumerable
    attr_reader :fields
    def initialize(reply)
      @fields, @rows = reply.values_at("fields", "rows")
      @affected = reply.fetch("affected")
    end
    def count = @rows.size
    alias size count
    def each(as: :hash, symbolize_keys: false, **)
      return enum_for(:each, as: as, symbolize_keys: symbolize_keys) unless block_given?
      keys = symbolize_keys ? fields.map(&:to_sym) : fields
      @rows.each { |row| yield(as == :array ? row : keys.zip(row).to_h) }
      self
    end
  end
end
