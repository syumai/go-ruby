require_relative "../../../nokogiri"
require "gruby_nokogiri"
require "rubygems" unless defined?(Gem::Platform)
module Nokogiri
  LIBXML_COMPILED_VERSION, LIBXML_LOADED_VERSION, LIBXSLT_COMPILED_VERSION,
    LIBXSLT_LOADED_VERSION, LIBXML_ICONV_ENABLED, LIBXML_ZLIB_ENABLED,
    LIBXML_HTTP_ENABLED = Native.versions
  PACKAGED_LIBRARIES = PRECOMPILED_LIBRARIES = false
  LIBXML_MEMORY_MANAGEMENT = "default"
  LIBXSLT_DATETIME_ENABLED = false
end
require_relative "nokogiri/version"
# The SDK does not register Gumbo or EXSLT handlers.
def Nokogiri.uses_gumbo? = false
require_relative "nokogiri/class_resolver"
require_relative "nokogiri/css"
module Nokogiri
  module Test
    def self.__foreign_error_handler(&observer)
      raise LocalJumpError, "no block given" unless observer
      Native.singleton_class.prepend(ErrorNotifications) unless @observer
      Native.watch_errors(true)
      @observer = observer
      nil
    end

    def self.flush
      return unless @observer
      Native.watch_errors(true).times { @observer.call }
    end
  end

  module ErrorNotifications
    %i[read_memory xpath reader_rows encoding_name save_xml].each do |operation|
      define_method(operation) do |*args|
        begin
          super(*args)
        ensure
          Test.flush
        end
      end
    end
  end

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
module Nokogiri::XML
  class Namespace
    attr_reader :prefix, :href
    def initialize(document, prefix, href)
      @document, @prefix, @href = document, prefix, href
    end
  end

  class Node
    attr_reader :document, :namespace, :line

    def namespace_definitions = @definitions || []
    def values = @attrs.values
    def keys = @attrs.keys
    def attribute_nodes = attributes.values
    def attribute(key) = attributes[key.to_s]
    def attributes
      @attributes ||= @attrs.to_h do |name, value|
        [name, Attr.new(@document, name).tap do |attr|
          attr.parent = self
          attr.value = value
          ns = @attribute_ns && @attribute_ns[name]
          attr.instance_variable_set(:@namespace, Namespace.new(@document, *ns)) if ns
        end]
      end
    end
  end

  class Attr < Node
    def initialize(document, name)
      @document, @name, @text, @attrs = document, name, "", {}
    end

    def value=(value)
      @text = value.to_s
      parent.instance_variable_get(:@attrs)[@name] = @text if parent
      @text
    end
  end
end
require_relative "nokogiri/xml/attr"
require_relative "nokogiri/xml/character_data"
require_relative "nokogiri/xml/text"
require_relative "nokogiri/xml/cdata"
module Nokogiri::XML
  class CharacterData
    def initialize(document, content)
      raise ArgumentError, "expected a document or node" unless Node === document
      @document = Document === document ? document : document.document
      @name = Comment === self ? "comment" : "text"
      @format, @attrs = "xml", {}
      self.native_content = content
      yield self if block_given?
    end

    def native_content=(value)
      @text = value.to_s
      @markup = case self
      when Comment then "<!--#{@text}-->"
      when CDATA then "<![CDATA[#{@text}]]>"
      else @text.gsub("&", "&amp;").gsub("<", "&lt;").gsub(">", "&gt;")
      end
    end
  end

  class Comment < CharacterData
    def comment? = true
  end
end
require_relative "nokogiri/xml/processing_instruction"
require_relative "nokogiri/xml/element_content"
require_relative "nokogiri/xml/attribute_decl"
require_relative "nokogiri/xml/element_decl"
require_relative "nokogiri/xml/entity_decl"
require_relative "nokogiri/xml/entity_reference"
require_relative "nokogiri/xml/dtd"
require_relative "nokogiri/xml/notation"
require_relative "nokogiri/xml/schema"
require_relative "nokogiri/xml/relax_ng"
require_relative "nokogiri/xml/xpath_context"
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
require_relative "nokogiri/html4/element_description"
require_relative "nokogiri/html4/encoding_reader"

module Nokogiri
  def self.HTML4(...) = HTML4::Document.parse(...)
  def HTML4.fragment(...) = HTML4::DocumentFragment.parse(...)
  def XML.fragment(...) = XML::DocumentFragment.parse(...)

  class HTML4::ElementDescription
    def self.[](name)
      row = Native.html_element(name)
      new(row) if row
    end
    def initialize(row) = @row = row
    %i[name implied_start_tag? implied_end_tag? save_end_tag? empty? deprecated?
       inline? description sub_elements default_sub_element optional_attributes
       deprecated_attributes required_attributes].each_with_index do |method, index|
      define_method(method) { @row[index] }
    end
  end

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

    def write_to(io, encoding: "UTF-8")
      raise ArgumentError, "XML document required" unless @format == "xml"
      data = Native.save_xml(@markup, encoding.to_s)
      io.write(data) if data
      io
    end

    def xpath(path)
      result = Native.xpath(@format == "html", @markup, path)
      return result unless result.is_a?(Array)
      nodes = XML::NodeSet.new(result.map do |name, text, markup, attrs, ns, definitions, line, type|
        if type == 3 || type == 8
          node = (type == 8 ? XML::Comment : XML::Text).new(self, text)
        elsif type == 2
          node = XML::Attr.new(self, name)
          node.value = text
        else
          values = attrs.to_h { |key, value, _| [key, value] }
          node = XML::Node.new({"Name"=>name, "Text"=>text, "Markup"=>markup, "Attrs"=>values}, @format)
          node.instance_variable_set(:@attribute_ns, attrs.to_h { |key, _, info| [key, info] })
        end
        node.instance_variable_set(:@line, line)
        node.instance_variable_set(:@namespace, XML::Namespace.new(self, *ns)) if ns
        node.instance_variable_set(:@definitions, definitions.map { |info| XML::Namespace.new(self, *info) })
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
