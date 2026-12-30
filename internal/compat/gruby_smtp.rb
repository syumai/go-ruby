require "mail"
require "go_services"

module GrubySMTP
  def deliver!(mail)
    envelope = Mail::SmtpEnvelope.new(mail)
    reply = GoServices.request(op: "smtp", from: envelope.from, recipients: envelope.to,
                               payload: [envelope.message].pack("m0"))
    raise IOError, reply.fetch("error") unless reply["delivered"]
    self
  end
end
Mail::SMTP.prepend(GrubySMTP)
