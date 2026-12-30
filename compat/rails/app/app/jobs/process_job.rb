class ProcessJob < ActiveJob::Base
  retry_on RuntimeError, wait: 0, attempts: 2
  def perform(record)
    record.increment!(:attempts)
    raise "retry" if executions == 1
    ReceiptMailer.received(record).deliver_later
  end
end
