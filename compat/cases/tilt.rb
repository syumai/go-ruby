require 'tilt'

raise 'unexpected result' unless Tilt::ERBTemplate.new { '<%= x + 1 %>' }.render(nil, x: 2) == '3'
