require "sqlite3/native_resultset"

# The native bulk readers stay inside C until the entire result is materialized.
# Yield to Ruby between sqlite3_step calls when a cooperative deadline is active.
module SQLite3::CooperativeRows
  def to_a
    return super unless Thread.current[:gruby_timeout]
    map { |row| row }
  end
end

SQLite3::ResultSet.prepend(SQLite3::CooperativeRows)
SQLite3::HashResultSet.prepend(SQLite3::CooperativeRows)
