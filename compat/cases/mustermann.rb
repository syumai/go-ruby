require 'mustermann'

raise 'unexpected result' unless Mustermann.new('/items/:id').params('/items/42') == {'id' => '42'}
