require "go_services"
require "tempfile"
require "active_storage/transformers/transformer"

class GrubyVariant < ActiveStorage::Transformers::Transformer
  private

  def process(file, format:)
    raise ArgumentError, "expected a single resize" unless transformations.length == 1
    mode, dimensions = transformations.first
    unless dimensions.is_a?(Array) && dimensions.size == 2 && dimensions.all? { |v| Integer === v && v.positive? }
      raise ArgumentError, "expected positive width and height"
    end
    raise ArgumentError, "image exceeds 8 MiB" if file.size > 8 * 1024 * 1024
    reply = GoServices.request(op: "variant", mode: mode, width: dimensions[0], height: dimensions[1],
                               format: format.to_s, payload: [file.read].pack("m0"))
    raise ArgumentError, reply["error"] if reply["error"]
    out = Tempfile.new("variant", binmode: true)
    out.write(reply.fetch("data").unpack1("m0"))
    out.rewind
    out
  rescue
    out&.close!
    raise
  end
end

ActiveStorage.variant_transformer = GrubyVariant
