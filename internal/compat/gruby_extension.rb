require "go_services"

module GrubyExtension
  def self.call(name, index, args)
    input = args.map do |arg|
      tag, data = case arg
                  when String then ["s", arg.b]
                  when Integer
                    raise RangeError unless arg.bit_length <= 63
                    ["i", arg.to_s]
                  when nil then ["n", ""]
                  when true then ["t", ""]
                  when false then ["f", ""]
                  else raise TypeError, "unsupported extension argument"
                  end
      tag + [data.bytesize].pack("V") + data + "\0"
    end.join
    raise ArgumentError, "extension input exceeds 64 KiB" if input.bytesize > 65536
    reply = GoServices.request(op: "extension", driver: name, id: index, payload: [input].pack("m0"))
    raise RuntimeError, reply["error"] if reply["error"]
    result = reply.fetch("value").unpack1("m0")
    case result.byteslice(0, 1)
    when "s" then result.byteslice(1..)
    when "a" then args.fetch(result.getbyte(1))
    when "i" then result.unpack1("@1q<")
    when "t" then true
    when "f" then false
    when "n" then nil
    else raise TypeError, "invalid extension result"
    end
  end
end
