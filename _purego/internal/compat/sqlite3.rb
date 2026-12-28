require "sql_connection"

module SQLite3
  class Blob < String; end
  class Exception < StandardError; end
  class SQLException < Exception; end
  class CantOpenException < Exception; end

  class Database < GoSQL::Connection
    attr_accessor :results_as_hash
    attr_reader :last_insert_row_id, :changes

    def initialize(path, results_as_hash: false)
      raise CantOpenException, "purego SQLite only accepts :memory:" unless path == ":memory:"
      super("sqlite3", SQLException)
      @results_as_hash = results_as_hash
      @changes = @last_insert_row_id = 0
      return unless block_given?
      begin
        yield self
      ensure
        close
      end
    end

    def execute(sql, *args)
      args = args.first if args.length == 1 && args.first.is_a?(Array)
      reply = super(sql, args.map { |arg| arg.is_a?(Blob) ? {blob: [arg].pack("m0")} : arg })
      if reply.key?("last_id")
        @changes = reply.fetch("affected")
        @last_insert_row_id = reply.fetch("last_id")
      end
      rows = reply.fetch("rows")
      rows.each do |row|
        row.map! { |value| value.is_a?(Hash) ? Blob.new(value.fetch("blob").unpack1("m0")) : value }
      end
      rows = rows.map { |row| reply.fetch("fields").zip(row).to_h } if results_as_hash
      return rows unless block_given?
      rows.each { |row| yield row }
      self
    end

    def get_first_row(sql, *args) = execute(sql, *args).first
    def get_first_value(sql, *args)
      row = get_first_row(sql, *args)
      row.is_a?(Hash) ? row.values.first : row&.first
    end

    def transaction(mode = :deferred)
      raise ArgumentError unless [:deferred, :immediate, :exclusive].include?(mode)
      execute("BEGIN #{mode} TRANSACTION")
      return true unless block_given?
      committed = false
      begin
        result = yield self
        commit
        committed = true
        result
      ensure
        rollback unless committed
      end
    end

    def commit = execute("COMMIT")
    def rollback = execute("ROLLBACK")
  end
end
