require 'liquid'

raise 'unexpected result' unless Liquid::Template.parse('{{ x | upcase }}').render('x' => 'tea') == 'TEA'
