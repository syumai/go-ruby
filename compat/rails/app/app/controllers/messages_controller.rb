class MessagesController < ActionController::Base
  protect_from_forgery with: :exception
  def create
    record = Message.new(body: params.require(:body))
    record.description = "<p>hello <strong>world</strong></p><ol><li>first</li><li>second</li></ol>"
    record.document.attach(io: StringIO.new(record.body), filename: "note.txt", content_type: "text/plain")
    record.save!
    ProcessJob.set(wait: 0.2.seconds).perform_later(record)
    session[:message_id] = record.id
    render json: { id: record.id }, status: :created
  end

  def index
    return render :index unless request.format.json?
    record = Message.find(session.fetch(:message_id))
    mail = ActionMailer::Base.deliveries.last
    if mail && !ActionMailbox::InboundEmail.exists?
      ActionMailbox::InboundEmail.create_and_extract_message_id!(mail.encoded)
    end
    render json: {
      body: record.body, ciphertext: record.ciphertext_for(:body),
      file: record.document.download, text: record.description.to_plain_text, html: record.description.body.to_s,
      attempts: record.attempts, mail: mail&.body&.decoded, subject: Rails.cache.read("subject"),
      status: ActionMailbox::InboundEmail.first&.status
    }
  end
end
