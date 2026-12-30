class MessagesController < ActionController::Base
  protect_from_forgery with: :exception
  def exercise
    trix = %q(<figure data-trix-attachment='{"filename":"example.txt","contentType":"text/plain"}'>old</figure>)
    canonical = ActionText::Content.new(trix).to_html
    raise canonical unless canonical.include?('<action-text-attachment') && canonical.include?('filename="example.txt"') && !canonical.include?("old")
    message = ReceiptMailer.received(Message.first!).message
    message.delivery_method(:smtp)
    message.deliver!
    ResumeJob.set(wait: 5.seconds).perform_later
    head :ok
  end

  def thumbnail
    # A 4x2 RGB PNG fixture, with no external image tools.
    chunk = ->(kind, data) { [data.bytesize].pack("N") + kind + data + [Zlib.crc32(kind + data)].pack("N") }
    png = "\x89PNG\r\n\x1a\n".b + chunk.call("IHDR", [4,2,8,2,0,0,0].pack("NNCCCCC")) +
          chunk.call("IDAT", Zlib.deflate(("\x00" + "\xff\x00\x00".b * 4) * 2)) + chunk.call("IEND", "".b)
    blob = ActiveStorage::Blob.create_and_upload!(io: StringIO.new(png), filename: "sample.png", content_type: "image/png")
    bytes = blob.variant(resize_to_limit: [2, 2], format: :png).processed.download
    render json: {dimensions: bytes[16, 8].unpack("NN")}
  end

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
