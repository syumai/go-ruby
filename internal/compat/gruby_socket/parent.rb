# Both endpoints live inside guest Ruby VMs. The Go runner only transports
# bounded messages while the child waits for its parent to run a server task.
module GuestProcess
  class << self
    attr_accessor :parent_ports
  end

  class SocketRelay
    def initialize(listeners, &on_message)
      @on_message = on_message
      @listeners = listeners
      @sockets = {}
      @next_id = 0
    end

    def run(code, input, cwd)
      prefix = "require 'gruby_socket/parent'; GuestProcess.parent_ports = #{@listeners.keys.inspect}\n"
      reply = GoServices.request(op: "ruby", action: "start", cwd: cwd, stdin: [input].pack("m0"), payload: [prefix + code].pack("m0"))
      while reply.key?("socket") || reply.key?("message")
        id = reply.fetch("id")
        data = if reply.key?("message")
          raise IOError, "unexpected Ractor message" unless @on_message
          @on_message.call(reply.fetch("message").unpack1("m0"))
          nil
        else
          exchange(*JSON.parse(reply.fetch("socket")))
        end
        reply = GoServices.request(op: "ruby", action: "resume", id: id, payload: JSON.generate(data))
        id = nil
      end
      reply
    ensure
      GoServices.request(op: "ruby", action: "cancel", id: id) if id
      @sockets.each_value(&:close)
    end

    private

    def exchange(action, id, arg = nil)
      if action == "connect"
        listener = @listeners[id]
        return ["refused"] unless listener && !listener.closed? && @sockets.size < 128 &&
          BasicSocket::BINDINGS[:tcp][id].equal?(listener)
        socket = TCPSocket.new("127.0.0.1", id)
        @sockets[@next_id += 1] = socket
        return ["ok", @next_id, socket.local_address.ip_port]
      end
      socket = @sockets.fetch(id)
      case action
      when "close"
        socket.setsockopt(Socket::Option.linger(true, 0)) if arg == "reset"
        @sockets.delete(id).close
      when "shutdown"
        socket.close_write
      when "read", "writable"
        # Run cooperative accept/read/write tasks while they can make
        # progress. Bound work per request even if a task stays runnable.
        32.times do
          ready = action == "read" ? socket.guest_readable? : socket.guest_writable?
          break if ready || !Task.step
        end
        return ["ok", socket.guest_writable?] if action == "writable"
        data = socket.read_nonblock(16384, exception: false)
        return ["wait"] if data == :wait_readable
        return ["eof"] unless data
        return ["ok", [data].pack("m0")]
      when "write"
        bytes = arg.unpack1("m0")
        raise ArgumentError, "oversized stream write" if bytes.bytesize > 16384
        count = socket.write_nonblock(bytes, exception: false)
        return count == :wait_writable ? ["wait"] : ["ok", count]
      else
        raise ArgumentError, "unknown stream request"
      end
      ["ok"]
    rescue Errno::ECONNRESET
      ["reset"]
    rescue Errno::EPIPE
      ["pipe"]
    rescue Errno::ECONNREFUSED
      ["refused"]
    end
  end
end

module GuestParentStream
  # Retain the normal guest input buffer so gets, ungetbyte and readpartial
  # have the same semantics as local sockets.
  Peer = Struct.new(:closed_write?) do
    # The parent endpoint applies SO_LINGER when the relay closes.
    def reset_connection = nil
  end
  def connect_parent(address)
    require "go_services"
    _, @parent_id, port = relay("connect", address.ip_port)
    attach(Peer.new(false), endpoint("127.0.0.1", port), address)
    0
  end

  private def relay(action, id = @parent_id, data = nil)
    request = JSON.generate([action, id, data])
    reply = JSON.parse(GoServices.request(op: "ruby", action: "socket", payload: request).fetch("data"))
    case reply.first
    when "refused" then raise Errno::ECONNREFUSED
    when "reset" then raise Errno::ECONNRESET
    when "pipe" then raise Errno::EPIPE
    end
    reply
  end

  def guest_readable?
    return true unless @input.empty? && !@peer.closed_write?
    status, data = relay("read")
    return false if status == "wait"
    if status == "eof"
      @peer[:closed_write?] = true
    else
      @input << data.unpack1("m0")
    end
    true
  end

  def guest_writable? = relay("writable")[1]
  def read_nonblock(length, buffer = nil, exception: true)
    check_open
    guest_readable? if length > 0
    super
  end

  def write_nonblock(bytes, exception: true)
    check_open
    raise IOError, "closed write stream" if closed_write?
    status, count = relay("write", @parent_id, [bytes.byteslice(0, 16384)].pack("m0"))
    return count if status == "ok"
    raise IO::EAGAINWaitWritable if exception
    :wait_writable
  end

  def close_write
    check_open
    relay("shutdown") unless closed_write?
    super
  end

  def close
    relay("close", @parent_id, @linger == [true, 0] ? "reset" : nil) if @parent_id && !closed?
    super
  end
end
