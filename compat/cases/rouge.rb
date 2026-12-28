require 'rouge'

raise 'unexpected result' unless Rouge.highlight('puts 42', 'ruby', 'html').include?('>42</span>')
