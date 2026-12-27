$stdout.sync = true
while (line = STDIN.gets)
  puts TOPLEVEL_BINDING.eval(line).inspect
end
