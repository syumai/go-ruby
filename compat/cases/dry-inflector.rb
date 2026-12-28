require 'dry/inflector'

raise 'unexpected result' unless Dry::Inflector.new.pluralize('child') == 'children'
