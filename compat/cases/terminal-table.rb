require 'terminal-table'

raise 'unexpected result' unless Terminal::Table.new(rows: [['a', 'b']]).to_s.include?('| a | b |')
