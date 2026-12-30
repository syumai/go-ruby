# Authoritative only for guest loopback. An explicit guest listener on
# port 53 takes precedence. Never forward packets to the host resolver.
module GuestLoopbackDNS
  def self.reply(bytes)
    return if bytes.bytesize > 512
    require "resolv"
    dns = Resolv::DNS
    query = dns::Message.decode(bytes)
    return unless query.qr.zero? && query.opcode.zero? && query.question.size == 1
    name, type = query.question.first
    answer = dns::Message.new(query.id)
    answer.qr = 1
    answer.rd = query.rd
    answer.aa = 1
    answer.add_question(name, type)
    resource = dns::Resource::IN
    case name.to_s.downcase
    when "localhost"
      answer.add_answer(name, 60, resource::A.new("127.0.0.1")) if type == resource::A
      answer.add_answer(name, 60, resource::AAAA.new("::1")) if type == resource::AAAA
    when "1.0.0.127.in-addr.arpa", Resolv::IPv6.create("::1").to_name.to_s
      if type == resource::PTR
        answer.add_answer(name, 60, resource::PTR.new(dns::Name.create("localhost.")))
      end
    else
      answer.rcode = dns::RCode::NXDomain
    end
    answer.encode
  rescue Resolv::DNS::DecodeError, ArgumentError
    nil
  end
end
