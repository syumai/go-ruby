class ReceiptMailer < ActionMailer::Base
  def received(record)
    mail(from: "sender@example.org", to: "receiver@example.org", subject: "Receipt", body: record.body)
  end
end
