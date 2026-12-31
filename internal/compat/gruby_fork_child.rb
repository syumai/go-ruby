require "socket"
require "go_services"

module GuestProcess
  def self.fork_request(action, id, data = nil)
    payload = JSON.generate([action, id, data])
    JSON.parse(GoServices.request(op: "ruby", action: "socket", payload: payload).fetch("data"))
  end

  module InheritedServer
    def accept
      check_open
      _, id, port = GuestProcess.fork_request("accept", local_address.ip_port)
      socket = TCPSocket.allocate.extend(GuestParentStream)
      socket.instance_variable_set(:@parent_id, id)
      socket.__send__(:attach, GuestParentStream::Peer.new(false), local_address,
                      Addrinfo.tcp("127.0.0.1", port))
      socket
    end
  end

  module InheritedPipe
    def write(*args)
      raise IOError if closed? || closed_write?
      args.sum do |value|
        data = value.to_s.b
        off = 0
        while off < data.bytesize
          off += GuestProcess.fork_request("pipe_write", @fork_pipe, [data.byteslice(off, 16384)].pack("m0"))[1]
        end
        off
      end
    end

    def read(length = nil, buffer = nil)
      raise IOError if closed? || closed_read?
      @bytes ||= +"".b
      until length && @bytes.size >= length
        part = GuestProcess.fork_request("pipe_read", @fork_pipe)[1].unpack1("m0")
        break if part.empty?
        @bytes << part
      end
      data = @bytes.slice!(0, length || @bytes.size)
      buffer&.replace(data)
      (buffer || data) unless length && length > 0 && data.empty?
    end

    def close
      GuestProcess.fork_request("pipe_close", @fork_pipe) unless closed?
      super
    end
  end

  def self.fork_binding = Object.new.instance_eval { binding }

  def self.run_fork(source, captures)
    env = fork_binding
    objects = {}.compare_by_identity
    captures.each do |key, entry|
      type, value, writing = entry
      object = objects[entry] ||= case type
      when :value then Marshal.load(value)
      when :listener
        TCPServer.new("127.0.0.1", value).extend(InheritedServer)
      when :pipe
        reader, writer = IO.pipe
        (writing ? reader : writer).close
        io = (writing ? writer : reader).extend(InheritedPipe)
        io.instance_variable_set(:@fork_pipe, value)
        io
      end
      if key.start_with?("@")
        env.receiver.instance_variable_set(key, object)
      else
        env.local_variable_set(key, object)
      end
    end
    env.eval("proc " + source).call
  end
end
