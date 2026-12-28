require 'minitest'

test = Minitest::Test.new('sample')
test.assert_equal(2, 1 + 1)
raise 'unexpected result' unless test.assertions == 1
