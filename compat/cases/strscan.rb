require 'strscan'

scanner = StringScanner.new('tea:42')
raise 'token' unless scanner.scan(/\w+/) == 'tea'
raise 'remainder' unless scanner.rest == ':42'
