require 'semantic'

raise 'unexpected result' unless Semantic::Version.new('2.10.0') > Semantic::Version.new('2.9.0')
