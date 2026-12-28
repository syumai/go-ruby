require_relative 'lib/greeting'
puts Greeting.message(ARGV.fetch(0, 'Ruby'))
