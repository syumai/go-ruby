require 'kramdown'

raise 'unexpected result' unless Kramdown::Document.new('**tea**').to_html.strip == '<p><strong>tea</strong></p>'
