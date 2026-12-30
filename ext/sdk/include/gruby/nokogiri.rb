require_relative "../../../nokogiri"
require "gruby_nokogiri"
require "rubygems" unless defined?(Gem::Platform)
require_relative "nokogiri/version"
require_relative "nokogiri/class_resolver"
require_relative "nokogiri/css"
module Nokogiri
  # Keep aliases local to the VM. libxml's global aliases are shared by
  # other Ruby sessions and unrelated native users of the library.
  class EncodingHandler
    @aliases = {}
    attr_reader :name
    def initialize(name) = @name = name

    class << self
      def [](key)
        name = Native.encoding_name(@aliases.fetch(key.upcase, key))
        new(name) if name
      end

      def alias(name, key)
        @aliases[key.upcase] = name.dup
        key
      end
      def delete(key) = (true if @aliases.delete(key.upcase))
      def clear_aliases!
        @aliases.clear
        self
      end
    end
  end

  def self.install_default_aliases
    warn "Nokogiri.install_default_aliases is deprecated", category: :deprecated
    EncodingHandler.install_default_aliases
  end
end
require_relative "nokogiri/encoding_handler"
require_relative "nokogiri/xml/pp"
require_relative "nokogiri/xml/namespace"
require_relative "nokogiri/xml/xpath"
require_relative "nokogiri/xml/parse_options"
module Nokogiri::XML
  class Reader
    def self.from_memory(source, url, encoding, options)
      raise ArgumentError, "only UTF-8 supported" if encoding && Encoding.find(encoding) != Encoding::UTF_8
      raise ArgumentError, "unsupported XML reader options" unless options.zero?
      allocate.tap { |reader| reader.send(:initialize, source, url, encoding) }
    end

    class << self
      alias from_io from_memory
    end

    def read
      @rows ||= Nokogiri::Native.reader_rows(@source.respond_to?(:read) ? @source.read : @source)
      @current = @rows.shift
      self if @current
    end

    %i[name local_name namespace_uri prefix node_type depth empty_element? value
       value? lang attribute_count default? xml_version attributes?].each_with_index do |field, index|
      define_method(field) { @current && @current[index] }
    end
  end

  def self.Reader(...) = Reader.new(...)
end
require_relative "nokogiri/xml/reader"
require_relative "nokogiri/xslt"
require_relative "nokogiri/xml/builder"
require_relative "nokogiri/html4/builder"
require_relative "nokogiri/xml/sax"
require_relative "nokogiri/html4/sax/parser_context"
require_relative "nokogiri/html4/sax/parser"
require_relative "nokogiri/html4/sax/push_parser"
require_relative "nokogiri/html4/entity_lookup"

module Nokogiri
  class HTML4::EntityLookup
    alias __native_get get
    def get(name)
      fields = __native_get(name)
      HTML4::EntityDescription.new(*fields) if fields
    end
  end
  HTML4::NamedCharacters = HTML4::EntityLookup.new

  XML::Node.include(ClassResolver)
  class XML::Document
    attr_reader :errors

    def xpath(path)
      result = Native.xpath(@format == "html", @markup, path)
      return result unless result.is_a?(Array)
      nodes = XML::NodeSet.new(result.map do |name, text, markup, attrs|
        node = XML::Node.new({"Name"=>name, "Text"=>text, "Markup"=>markup, "Attrs"=>attrs}, @format)
        node.instance_variable_set(:@document, self)
        decorate(node)
        node
      end)
      decorate(nodes)
      nodes
    end

    def self.parse(source, url = nil, encoding = nil, options = nil)
      source = source.read if source.respond_to?(:read)
      read_memory(source.to_s, url, encoding, options)
    end

    def self.read_memory(source, url, encoding, options)
      raise ArgumentError, "only UTF-8 supported" unless encoding.nil? || Encoding.find(encoding) == Encoding::UTF_8
      html = self == HTML4::Document
      markup, text, errors = Native.read_memory(html, source, options.nil? || (Integer(options) & 1) != 0)
      doc = new({"Markup" => markup, "Text" => text, "Attrs" => {}}, html ? "html" : "xml")
      doc.instance_variable_set(:@errors, errors.map { |message| XML::SyntaxError.new(message) })
      doc
    end
  end
end
