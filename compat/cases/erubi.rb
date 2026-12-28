require 'erubi'

raise 'unexpected result' unless eval(Erubi::Engine.new('<%= 2 * 3 %>').src, binding) == '6'
