require 'erb'

page = ERB.new('<%= ERB::Util.html_escape(title) %>')
raise 'unexpected result' unless page.result_with_hash(title: 'A&B') == 'A&amp;B'
