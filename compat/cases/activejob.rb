require 'active_support/all'
require 'active_job'

raise 'unexpected result' unless ActiveJob::Arguments.deserialize(ActiveJob::Arguments.serialize([{id: 3}])) == [{id: 3}]
