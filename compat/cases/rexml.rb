require 'rexml/document'

raise 'unexpected result' unless REXML::Document.new('<a><b>42</b></a>').root.elements['b'].text == '42'
