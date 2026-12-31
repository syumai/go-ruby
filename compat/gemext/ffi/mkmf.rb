# This fixture already ran the original extconf.rb and mkmf at build time.
require "gruby_prebuilt"
def create_makefile(target)
  GrubyPrebuilt.verify(Dir.pwd, target)
end
