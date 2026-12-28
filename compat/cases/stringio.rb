require 'stringio'

stream = StringIO.new
stream.write("a\x00b")
stream.rewind
raise 'binary data' unless stream.read(2) == "a\x00" && stream.read == 'b'
