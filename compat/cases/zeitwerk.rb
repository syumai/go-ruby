require 'zeitwerk'

Dir.mkdir('/models')
File.write('/models/order.rb', 'class Order; end')
loader = Zeitwerk::Loader.new
loader.push_dir('/models')
loader.setup
raise 'unexpected result' unless Order.name == 'Order'
