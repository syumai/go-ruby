require 'i18n'

I18n.backend.store_translations(:en, hi: 'Hello %{name}')
raise 'unexpected result' unless I18n.t(:hi, name: 'Ruby') == 'Hello Ruby'
