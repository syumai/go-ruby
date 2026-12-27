require "sql_connection"
module PG
  class Error < StandardError; end
  class ConnectionBad < Error; end
  class Result < GoSQL::Result
    alias ntuples size
    alias num_tuples size
    def nfields = fields.size
    def fname(i) = fields.fetch(i)
    def values = @rows
    def getvalue(row, col) = @rows.fetch(row).fetch(col)
    def [](i) = fields.zip(@rows.fetch(i)).to_h
    def cmd_tuples = @affected
    def clear = @rows.clear
  end
  class Connection < GoSQL::Connection
    def initialize(*args, **options)
      super("pg", Error)
    rescue Error => e
      raise ConnectionBad, e.message
    end
    def self.connect(...)
      connection = new(...)
      return connection unless block_given?
      begin
        yield connection
      ensure
        connection.close
      end
    end
    alias finish close
    alias finished? closed?
    def exec(sql, params = [])
      result = Result.new(execute(sql, params))
      return result unless block_given?
      begin
        yield result
      ensure
        result.clear
      end
    end
    alias exec_params exec
    alias query exec
    def transaction
      exec("BEGIN")
      value = yield self
      exec("COMMIT")
      value
    rescue Exception
      exec("ROLLBACK") unless closed?
      raise
    end
  end
  def self.connect(...) = Connection.connect(...)
end
