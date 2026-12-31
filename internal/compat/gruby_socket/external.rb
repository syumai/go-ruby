# The Go session checks every connect request against its own grants.
# Guest-visible addresses and IDs confer no rights outside that session.
require "go_services"

module GuestExternalStream
  Peer = Struct.new(:closed_write?) do
    def reset_connection = nil
  end

  def self.address(host, port)
    host = "[#{host}]" if host.include?(":")
    "#{host}:#{Integer(port)}"
  end

  def self.allowed?(host, port)
    GoServices.request(op: "tcp", action: "allowed", payload: address(host, port))["value"]
  end

  def connect_external(host, port)
    info = exchange_tcp("connect", GuestExternalStream.address(host, port))
    @tcp_id = info.fetch("id")
    attach(Peer.new(false), Addrinfo.new(info["local"], info["port"], Socket::SOCK_STREAM),
           Addrinfo.new(info["host"], Integer(port), Socket::SOCK_STREAM))
    0
  end

  private def exchange_tcp(action, payload = "")
    reply = GoServices.request(op: "tcp", action: action, id: @tcp_id || 0, payload: payload)
    case (error = reply["error"])
    when nil then reply
    when "denied" then raise NotImplementedError, "network sockets unavailable"
    else raise Errno.const_get(error)
    end
  end

  def external_stream? = true
  def guest_readable?
    return true unless @input.empty? && !@peer.closed_write?
    result = exchange_tcp("read")
    return false if result["wait"]
    if result["eof"]
      @peer[:closed_write?] = true
    else
      @input << result.fetch("data").unpack1("m0")
    end
    true
  end
  def guest_writable? = !closed_write?

  def read_nonblock(length, buffer = nil, exception: true)
    check_open
    guest_readable? if length > 0
    super
  end

  def write_nonblock(bytes, exception: true)
    check_open
    raise IOError, "closed write stream" if closed_write?
    exchange_tcp("write", [bytes.byteslice(0, 16384)].pack("m0")).fetch("value")
  end

  def close_write
    check_open
    exchange_tcp("shutdown") unless closed_write?
    super
  end

  def close
    exchange_tcp("close") if @tcp_id && !closed?
    super
  end
end
