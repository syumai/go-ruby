require 'unicode/display_width'

raise 'unexpected result' unless Unicode::DisplayWidth.of('あa') == 3
