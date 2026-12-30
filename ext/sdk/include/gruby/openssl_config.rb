module OpenSSL
  class ConfigError < OpenSSLError; end

  class Config
    include Enumerable
    DEFAULT_CONFIG_FILE = (ENV["OPENSSL_CONF"] || File.join(__dir__, "openssl.cnf")).dup.freeze
    MAX_BYTES = 65535

    def self.load(path = nil) = new(path)
    def self.parse_config(source) = parse(source).to_h
    def self.parse(source) = allocate.send(:read_config, source)

    def initialize(path = nil)
      read_config(path && (File.binread(path, MAX_BYTES + 1) || "".b))
    end

    def initialize_copy(other)
      super
      freeze
    end

    def sections = @sections.keys
    def [](section) = @sections.fetch(section, {}).dup
    def get_value(section, key)
      raise TypeError, "expected section and key" unless String === section && String === key
      @sections.dig(section, key) || (ENV[key] if section == "ENV") || @sections.dig("default", key)
    end
    def each
      return enum_for(:each) unless block_given?
      @sections.each do |section, values|
        values.each { |key, value| yield [section, key, value] }
      end
      self
    end
    def to_h = @sections.transform_values(&:dup)
    def to_s
      @sections.map do |section, fields|
        "[ #{section} ]\n" + fields.map { |key, value| "#{key}=#{value}\n" }.join + "\n"
      end.join
    end
    def inspect = "#<#{self.class} sections=#{sections.inspect}>"

    private

    # Includes resolve in the Wasm filesystem. Bound recursion, input size
    # and the number of files before passing the expanded text to libcrypto.
    def expand(source, depth, budget)
      budget[0] -= source.bytesize
      budget[1] -= 1
      raise ConfigError, "configuration exceeds SDK limits" if depth > 16 || budget.any?(&:negative?)
      source.each_line.map do |line|
        next line unless (match = /\A\s*\.include\s*(?:=\s*|\s+)(.+?)\s*\z/.match(line))
        path = match[1]
        paths = if File.directory?(path)
          Dir.children(path).grep(/\.(?:cnf|conf)\z/i).sort.map { |name| File.join(path, name) }
        else
          [path]
        end
        paths.filter_map do |file|
          next unless File.file?(file)
          content = File.binread(file, budget[0] + 1) || "".b
          expand(content, depth + 1, budget) + "\n"
        end.join
      end.join
    end

    # Resolve references against already parsed guest sections. libcrypto
    # never receives a dollar expression or a host environment lookup.
    def interpolate(text)
      return text unless text.include?("$")
      result = "".b
      section = "default"
      references = 0
      text.each_line.with_index(1) do |line, index|
        if (header = /\A\s*\[\s*([^\]]+?)\s*\]/.match(line))
          section = header[1]
        end
        if line.include?("$")
          config = OpenSSL.__config(result).to_h.transform_values(&:to_h)
          line = line.gsub(/\$(?:\{([\w:]+)\}|\(([\w:]+)\)|([\w:]+)|([({]))/) do
            reference = $1 || $2 || $3
            raise ConfigError, "error in line #{index}: no close brace" unless reference
            group, key = reference.split("::", 2)
            group, key = section, group unless key
            value = config.dig(group, key) || config.dig("default", key)
            raise ConfigError, "error in line #{index}: variable has no value" unless value
            references += 1
            if references > 256 || value.match?(/[\r\n]/) || value.bytesize > MAX_BYTES - result.bytesize
              raise ConfigError, "unsupported expansion"
            end
            value
          end
        end
        result << line
        raise ConfigError, "configuration exceeds SDK limits" if result.bytesize > MAX_BYTES
      end
      result
    end

    def read_config(source)
      source = source.read(MAX_BYTES + 1) || "".b if source.respond_to?(:read)
      @source = source && interpolate(expand(source.b, 0, [MAX_BYTES, 128])).freeze
      rows = @source ? OpenSSL.__config(@source) : []
      @sections = rows.to_h do |section, pairs|
        fields = pairs.to_h { |key, value| [key.freeze, value.freeze] }
        [section.freeze, fields.freeze]
      end.freeze
      freeze
    rescue ArgumentError => error
      raise ConfigError, error.message
    end
  end
end
