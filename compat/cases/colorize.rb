require 'colorize'

raise 'unexpected result' unless 'ruby'.green.uncolorize == 'ruby'
