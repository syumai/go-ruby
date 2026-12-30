require "rbs_extension"
module RBS::WASM
  module Runtime
    OK = 1
    PARSE_ERROR = 0
    INVALID_RANGE = -1
    INVALID_START_POS = -2
    def self.instance = self

    %i[parse_signature parse_type parse_method_type parse_type_params lex
       parse_inline_leading_annotation parse_inline_trailing_annotation].each_with_index do |name, op|
      define_singleton_method(name) do |source, encoding, *args|
        start = name == :lex ? 0 : args.shift
        finish = args.shift
        if [1, 2, 5, 6].include?(op)
          vars = args.shift&.map(&:to_s)&.join("\n")
        end
        length = RBS.__native_signature(source, start, finish) if op.zero? && !args.first && encoding == "UTF-8"
        if length
          status = OK
        else
          status, length = RBS.__native_parse(op, source, encoding, start, finish, vars, *args.values_at(0, 1, 2, 3))
        end
        bytes = "".b
        bytes << RBS.__native_read while bytes.bytesize < length
        [status, bytes]
      end
    end
  end
end

# Expose the binary format produced by the upstream C serializers. Parsing
# with forwarding enabled uses the same feature flag as MRI's private API.
module RBS::WASM::NativeParser
  def _parse_signature_to_bytes(buffer, start_pos, end_pos, enable)
    serialized(:parse_signature, buffer, start_pos, end_pos, enable)
  end

  def _parse_method_type_to_bytes(buffer, start_pos, end_pos, variables, require_eof, enable)
    serialized(:parse_method_type, buffer, start_pos, end_pos, variables, require_eof, enable)
  end

  def _parse_type_to_bytes(buffer, start_pos, end_pos, variables, require_eof, void, self_type, classish)
    serialized(:parse_type, buffer, start_pos, end_pos, variables, require_eof, void, self_type, classish)
  end

  def _parse_signature(buffer, start_pos, end_pos, enable)
    return super unless enable
    bytes = _parse_signature_to_bytes(buffer, start_pos, end_pos, enable)
    RBS::WASM::Deserializer.deserialize(bytes, buffer)
  end

  def _parse_method_type(buffer, start_pos, end_pos, variables, require_eof, enable)
    return super unless enable
    bytes = _parse_method_type_to_bytes(buffer, start_pos, end_pos, variables, require_eof, enable)
    RBS::WASM::Deserializer.deserialize(bytes, buffer) if bytes
  end

  private

  def serialized(method, buffer, start_pos, end_pos, *options)
    validate_position_range(buffer, start_pos, end_pos)
    validate_variables(options.first) unless method == :parse_signature
    text = buffer.content
    status, bytes = RBS::WASM::Runtime.public_send(method, text, text.encoding.name, start_pos, end_pos, *options)
    raise_parse_failure(buffer, status, bytes, start_pos, end_pos) unless status == RBS::WASM::Runtime::OK
    bytes unless bytes.empty?
  end
end

class RBS::Parser
  singleton_class.prepend(RBS::WASM::NativeParser)
end
