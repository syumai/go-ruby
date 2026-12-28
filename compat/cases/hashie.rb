require 'hashie'

raise 'unexpected result' unless Hashie::Mash.new(user: {id: 5}).user.id == 5
