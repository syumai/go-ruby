require 'minitest/autorun'
require 'greeting'

class GreetingTest < Minitest::Test
  def test_message
    assert_equal 'Hello, Ruby!', Greeting.message('Ruby')
  end
end
