class ReceiptMailbox < ApplicationMailbox
  def process
    Rails.cache.write("subject", mail.subject)
  end
end
