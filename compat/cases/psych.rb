require 'yaml'

raise 'unexpected result' unless YAML.safe_load("items:\n - tea") == {'items' => ['tea']}
