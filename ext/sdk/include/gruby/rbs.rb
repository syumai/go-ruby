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
        length = RBS.__native_signature(source, start, finish) if op.zero? && encoding == "UTF-8"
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
