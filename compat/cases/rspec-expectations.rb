require 'rspec/expectations'

include RSpec::Matchers
raise 'unexpected result' unless expect([1, 2]).to contain_exactly(2, 1)
