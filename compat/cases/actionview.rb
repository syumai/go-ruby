require 'active_support'
require 'active_support/core_ext/string/output_safety'
require 'action_view/buffers'

buffer = ActionView::OutputBuffer.new
buffer << '<'
raise 'unexpected result' unless buffer.to_s == '&lt;'
