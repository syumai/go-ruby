require 'action_view'

raise 'unexpected result' unless ActionView::Base.with_empty_template_cache.empty.render(inline: '<%= "<" %>') == '&lt;'
