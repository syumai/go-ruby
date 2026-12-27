def IO.console_size
  [ENV.fetch('LINES',24).to_i, ENV.fetch('COLUMNS',80).to_i]
end
