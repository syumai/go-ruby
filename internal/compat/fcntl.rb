# WASI has no kernel pipes. The guest IO.pipe implementation handles
# these commands using the numbers reserved by musl's fcntl.h.
require "fcntl.so"
module Fcntl
  F_SETPIPE_SZ = 1031 unless const_defined?(:F_SETPIPE_SZ, false)
  F_GETPIPE_SZ = 1032 unless const_defined?(:F_GETPIPE_SZ, false)
end
