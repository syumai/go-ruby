require 'mail'

raise 'unexpected result' unless Mail.read_from_string("Subject: Hello\r\n\r\nBody").subject == 'Hello'
