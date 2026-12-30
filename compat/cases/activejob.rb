require 'active_support/all'
require 'active_job'

raise 'unexpected result' unless ActiveJob::Arguments.deserialize(ActiveJob::Arguments.serialize([{id: 3}])) == [{id: 3}]

require "wasi/active_job"
class SnapshotJob < ActiveJob::Base
  self.queue_adapter = :wasi
  RESULTS = []
  def perform(value)
    RESULTS << value
  end
end

arg = { id: [1] }
SnapshotJob.set(wait: 1.hour).perform_later(arg)
arg[:id] << 2
SnapshotJob.perform_later(arg)
WASI::Jobs.tick
WASI::Jobs.tick
raise "early or reordered callback" unless SnapshotJob::RESULTS == [{ id: [1, 2] }]
WASI::Jobs.tick(Time.now.to_f + 7200)
raise "lost argument snapshot" unless SnapshotJob::RESULTS.last == { id: [1] } && WASI::Jobs.size.zero?
