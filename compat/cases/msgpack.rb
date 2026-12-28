require 'msgpack'

data = {'茶' => [1, true, nil]}
raise 'unexpected result' unless MessagePack.unpack(data.to_msgpack) == data
