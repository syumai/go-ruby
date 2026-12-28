require 'mustache'

raise 'unexpected result' unless Mustache.render('{{x}}', x: '<') == '&lt;'
