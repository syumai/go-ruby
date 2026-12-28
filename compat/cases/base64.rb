require 'base64'

raise 'unexpected result' unless Base64.strict_encode64("\xff".b) == '/w=='
