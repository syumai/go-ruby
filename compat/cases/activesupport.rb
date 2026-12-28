require 'active_support/core_ext/hash/keys'

raise 'unexpected result' unless {'a' => [{'b' => 1}]}.deep_symbolize_keys == {a: [{b: 1}]}
