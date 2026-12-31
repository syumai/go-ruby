require_relative "../../../nokogiri"
require "gruby_nokogiri"
require "objspace"

module Nokogiri
  # Documents retain a guest snapshot, not a host pointer. Estimate the
  # cost of materializing the current tree only on explicit inspection.
  module DocumentMemory
    def memsize_of(object)
      size = super
      return size unless XML::Document === object
      markup = object.instance_variable_get(:@markup)
      return size unless String === markup
      html = object.instance_variable_get(:@format) == "html"
      size + (Native.document_size(markup, html) || markup.bytesize)
    end
  end
  ObjectSpace.singleton_class.prepend(DocumentMemory)
end
require "rubygems" unless defined?(Gem::Platform)
module Nokogiri
  LIBXML_COMPILED_VERSION, LIBXML_LOADED_VERSION, LIBXSLT_COMPILED_VERSION,
    LIBXSLT_LOADED_VERSION, LIBXML_ICONV_ENABLED, LIBXML_ZLIB_ENABLED,
    LIBXML_HTTP_ENABLED, LIBXSLT_DATETIME_ENABLED = Native.versions
  PACKAGED_LIBRARIES = PRECOMPILED_LIBRARIES = false
  LIBXML_MEMORY_MANAGEMENT = "default"
end
require_relative "nokogiri/version"
module Nokogiri
  remove_const(:HTML5) if HTML5.equal?(HTML4)
  def self.uses_gumbo? = true
  module Gumbo
    NAMESPACES = {"svg"=>"http://www.w3.org/2000/svg", "math"=>"http://www.w3.org/1998/Math/MathML",
                  "xlink"=>"http://www.w3.org/1999/xlink"}.freeze

    # Mirror html5_attributes.h when rebuilding an edited subtree. Keep
    # XML namespace declarations separate from ordinary HTML attributes.
    def self.snapshot_attributes(attrs, nodes)
      attrs.map do |key, value|
        namespace = nodes&.[](key)&.namespace
        if namespace&.href == "http://www.w3.org/XML/1998/namespace"
          key = "xml:#{key.split(":").last}"
        elsif key == "xmlns" || key.start_with?("xmlns:", "gruby-html5-") ||
              key.match?(/\A[@:]|[^[:alnum:]:_.-]/)
          raise ArgumentError, "invalid HTML5 attribute" if key.match?(/[\x00-\x20"'<>\/=]/)
          key = "gruby-html5-#{key.unpack1("H*")}"
        end
        [key, value]
      end
    end

    def self.snapshot(input, context, max_attributes:, max_errors:, max_tree_depth:, parse_noscript_content_as_text: false)
      tag = context.respond_to?(:name) ? context.name : context
      ns = case context.respond_to?(:namespace) && context.namespace&.href
      when "http://www.w3.org/2000/svg" then 1
      when "http://www.w3.org/1998/Math/MathML" then 2
      else 0
      end
      mode = context.respond_to?(:document) ? context.document.quirks_mode : nil
      form = false
      encoding = nil
      if String === context
        prefix, sep, local = context.partition(":")
        if sep.empty?
          ns = {"svg"=>1, "math"=>2}.fetch(context.downcase, 0)
        else
          ns = {"svg"=>1, "math"=>2, "html"=>0}.fetch(prefix.downcase) { raise ArgumentError, "invalid context namespace" }
          tag = local
        end
        form = ns.zero? && tag.casecmp?("form")
      elsif context
        encoding = context["encoding"] if ns == 2 && tag == "annotation-xml"
        current = context
        seen = {}.compare_by_identity
        while current
          raise ArgumentError, "cyclic fragment context" if seen[current]
          seen[current] = true
          if current.element?
            raise TypeError, "expected a tag name" unless String === current.name
            form = true if !current.namespace && current.name.casecmp?("form")
          end
          current = current.respond_to?(:parent) ? current.parent : nil
        end
      end
      options = [parse_noscript_content_as_text, tag, ns, mode || 0, form, encoding]
      max_attributes = 4096 if max_attributes == -1
      buffer = "\0".b * [input.bytesize * 2, 1048576].min if input.bytesize >= 32768
      2.times do
        markup, text, quirks, doctype, errors, lines = Native.html5_document(input, [max_attributes, max_tree_depth, max_errors], options, buffer)
        if Integer === markup
          unless buffer && buffer.bytesize >= markup + text
            buffer = "\0".b * (markup + text)
            next
          end
          text = buffer.byteslice(markup, text).force_encoding("UTF-8")
          markup = buffer.byteslice(0, markup).force_encoding("UTF-8")
        end
        return [markup, text, quirks, doctype, errors, lines]
      end
      raise XML::SyntaxError, "HTML5 snapshot changed size"
    end

    def self.diagnostics(errors, url)
      errors.map do |line, column, code, message|
        error = XML::SyntaxError.new(message)
        {domain: 1, code: 1, level: 2, file: url, line: line, column: column, str1: code, int1: 0}.each do |name, value|
          error.instance_variable_set("@#{name}", value)
        end
        error
      end
    end

    def self.parse(input, url, klass, **options)
      markup, text, quirks, doctype, errors, lines = snapshot(input, nil, **options)
      doc = klass.new({"Markup"=>markup, "Text"=>text, "Attrs"=>{}})
      doc.instance_variable_set(:@format, "html5")
      doc.instance_variable_set(:@url, url)
      doc.instance_variable_set(:@source_lines, lines.to_h)
      doc.instance_variable_set(:@quirks_mode, quirks)
      doc.instance_variable_set(:@errors, diagnostics(errors, url))
      doc.create_internal_subset(doctype, nil, nil) if doctype && doctype.match?(/\A[A-Za-z_][A-Za-z0-9._:-]*\z/)
      doc
    end

    def self.fragment(fragment, input, context, **options)
      markup, text, quirks, _, errors = snapshot(input, context || "body", **options)
      fragment.errors = diagnostics(errors, "#fragment")
      fragment.instance_variable_set(:@quirks_mode, quirks)
      doc = fragment.document
      doc.instance_variable_set(:@format, "html5")
      fragment.instance_variable_set(:@context, "/*[1]")
      fragment.instance_variable_set(:@markup, markup.sub(/\A<html[^>]*>/, "").sub(%r{</html>\z}, ""))
      fragment.instance_variable_set(:@text, text)
      fragment.instance_variable_set(:@scope, NAMESPACES.filter_map { |key, uri| XML::Namespace.new(doc, key, uri) if markup.include?("xmlns:#{key}=") })
      fragment.instance_variable_set(:@children, nil)
    end
  end
end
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

  def Native.with_output(size)
    buffer = "\0".b * [size * 2, 1_048_576].min if size >= 32_768
    2.times do
      result = yield buffer
      return result unless Integer === result
      return buffer.byteslice(0, result).force_encoding("UTF-8") if buffer && buffer.bytesize >= result
      buffer = "\0".b * result
    end
    raise XML::SyntaxError, "output changed size"
  end

  def Native.build_element(tag, attributes, children)
    with_output(children.bytesize) do |buffer|
      element_xml_into(tag, attributes, children, buffer)
    end
  end

  module ErrorNotifications
    %i[read_memory xpath reader_rows encoding_name save_xml save_xml_options].each do |operation|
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

  remove_const(:HTML) if const_defined?(:HTML, false)
end
require_relative "nokogiri/encoding_handler"
require_relative "nokogiri/xml/pp"
require_relative "nokogiri/xml/syntax_error"
require_relative "nokogiri/xml/namespace"
module Nokogiri::XML
  class Namespace
    attr_reader :prefix, :href, :document
    def initialize(document, prefix, href)
      @document, @prefix, @href = document, prefix, href
    end
  end

  class Node
    attr_reader :document, :namespace, :line
    def line=(number)
      @line = number.to_int
    end
    def lang
      get("xml:lang") || (parent&.lang unless document?)
    end
    def lang=(language)
      set("xml:lang", String.try_convert(language) || raise(TypeError, "expected language"))
    end
    def content = @merged_into ? @merged_into.content : @text

    def namespace_definitions = @definitions || []
    def values = @attrs.values
    def keys = @attrs.keys
    # libxml supplies each attribute's local name and namespace. Index
    # by qualified name internally to retain e.g. both id and ns:id.
    def attribute_nodes
      @attributes ||= {}
      @attrs.map do |key, value|
        @attributes[key] ||= begin
          ns = @attribute_ns && @attribute_ns[key]
          prefix, sep, local = key.partition(":")
          if !ns && !sep.empty?
            href = if prefix == "xml"
              "http://www.w3.org/XML/1998/namespace"
            else
              owner = self
              owner = owner.parent while owner && !owner.namespaces.key?("xmlns:#{prefix}")
              owner&.namespaces&.fetch("xmlns:#{prefix}")
            end
            ns = [prefix, href] if href
          end
          attr = Attr.new(@document, ns ? local : key)
          attr.value = value
          attr.instance_variable_set(:@parts, @attribute_parts[key]) if @attribute_parts
          attr.instance_variable_set(:@qualified_name, key)
          attr.instance_variable_set(:@parent, self)
          attr.instance_variable_set(:@line, line)
          attr.instance_variable_set(:@namespace, Namespace.new(@document, *ns)) if ns
          attr
        end
      end
    end
    def attribute(key) = attributes[key.to_s]
    def attributes = attribute_nodes.to_h { |attr| [attr.name, attr] }
    def attribute_with_ns(name, href)
      attribute_nodes.find { |attr| attr.name == name && attr.namespace&.href == href }
    end
    def namespaced_key?(name, href) = !!attribute_with_ns(name, href)
  end

  class Attr < Node
    def initialize(document, name)
      raise ArgumentError, "expected a document" unless Document === document
      @node_type = ATTRIBUTE_NODE
      @document, @name, @text, @attrs = document, name, "", {}
    end

    def children
      @children ||= NodeSet.new(document, (@parts || [@text]).map do |part|
        child = Array === part ? EntityReference.new(document, part.first) : Text.new(document, part)
        child.instance_variable_set(:@parent, self)
        child
      end)
    end

    def add_child_node(node)
      node = node.text_target if node.text?
      raise ArgumentError, "expected text" unless Text === node
      node.unlink
      self.value = @text + node.text
      node
    end

    def value=(value)
      raise "uninitialized attribute" unless @document
      @children&.each { |child| child.instance_variable_set(:@parent, nil) }
      @children = @parts = nil
      @text = value.to_s
      @boolean = value.nil?
      if parent
        parent.instance_variable_get(:@attribute_parts)&.delete(@qualified_name || @name)
        parent.instance_variable_get(:@attrs)[@qualified_name || @name] = @text
        parent.refresh_markup
      end
      value
    end

    def native_write_to(io, encoding, indent, options)
      html = (options & SaveOptions::AS_HTML) != 0
      markup = Nokogiri::Native.attribute_xml(name, @text, html, @boolean)
      markup = " " + markup if html
      io.write(encoding ? markup.encode(encoding) : markup)
      io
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
      document, content = content, document if Text === self && !(CDATA === self) && Node === content
      unless Node === document
        raise(Comment === self ? ArgumentError : TypeError, "expected a document or node")
      end
      raise TypeError, "expected string content" unless String === content
      unless Document === document || Comment === self
        kind = CDATA === self ? "first parameter to CDATA" : "second parameter to Text"
        warn "Passing a Node as the #{kind}.new is deprecated. Please pass a Document instead."
      end
      @document = Document === document ? document : document.document
      @name = Comment === self ? "comment" : "text"
      @node_type = Comment === self ? COMMENT_NODE : CDATA === self ? CDATA_SECTION_NODE : TEXT_NODE
      @format, @attrs = "xml", {}
      self.native_content = content
      yield self if block_given?
    end

    def content=(value)
      self.native_content = value
    end

    # Upstream Text#content= calls this method directly. A merged wrapper
    # must keep updating the surviving node, including its serialized parent.
    def native_content=(value)
      return text_target.native_content = value if @merged_into
      @text = value.to_s
      @markup = case self
      when Comment then "<!--#{@text}-->"
      when CDATA then "<![CDATA[#{@text}]]>"
      else @text.gsub("&", "&amp;").gsub("<", "&lt;").gsub(">", "&gt;")
      end
      parent&.refresh_markup if @parent || @path
      value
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

module Nokogiri::XML
  # Resolve SYSTEM declarations only through guest IO. Native parsers
  # always get memory input with no base URI or external loading flags.
  module GuestSubset
    module_function

    def sibling(base, file)
      return unless file && !file.match?(/[:\\\0]/)
      dir = File.expand_path(base ? (base.end_with?("/") ? base : File.dirname(base)) : ".")
      return if file.include?("/") && !file.start_with?("/")
      return if file.split("/").intersect?([".", ".."])
      path = File.expand_path(file, dir)
      return unless File.dirname(path) == dir && File.file?(path) && !File.symlink?(path)
      bytes = File.binread(path, 65536)
      return unless bytes && bytes.bytesize < 65536
      bytes.force_encoding("UTF-8")
      bytes if bytes.valid_encoding?
    rescue SystemCallError
      nil
    end

    def declarations(name, base, system_id)
      bytes = sibling(base, system_id)
      return unless bytes && !bytes.match?(/<!ENTITY\s+%|<!DOCTYPE|\]>/)
      Nokogiri::Native.subset("<!DOCTYPE #{name} [#{bytes}]><#{name}/>", false)
    end

    # A parsed general entity is turned into an internal literal only
    # after its data is bounded and copied out of the guest filesystem.
    def literal(base, system_id)
      bytes = sibling(base, system_id)
      raise SyntaxError, "unavailable guest entity" unless bytes
      bytes = bytes.sub(/\A<\?xml\s+[^?]*\?>/, "")
      raise SyntaxError, "nested DTD in entity" if bytes.include?("<!DOCTYPE")
      bytes.gsub("%", "&#37;").gsub('"', "&#34;")
    end

    def prepare(source, base, options)
      return source if (options & (ParseOptions::DTDLOAD | ParseOptions::DTDVALID)).zero?
      return source unless source.include?("<!DOCTYPE")
      # Only replace a standalone external subset in the prolog. Do not
      # rewrite comments, CDATA, or documents with internal overrides.
      match = /\A(?:<\?xml\s+[^?]*\?>)?\s*(<!DOCTYPE\s+([^\s>]+)\s+SYSTEM\s+(["'])([^"']+)\3\s*>)/n.match(source.b)
      return source unless match
      name, file = match[2], match[4]
      data = declarations(name, base, file)
      return source unless data
      entries = +""
      data[3].each do |kind, key, _, fields|
        next unless kind == Node::ENTITY_DECL
        body = case fields[0]
        when EntityDecl::INTERNAL_GENERAL then fields[3].to_s.gsub('"', "&#34;")
        when EntityDecl::EXTERNAL_GENERAL_PARSED
          if (options & ParseOptions::NOENT) != 0 && source.b.include?("&#{key};".b)
            literal(base, fields[2])
          else
            ""
          end
        else next
        end
        entries << %Q{<!ENTITY #{key} "#{body}">}
        raise SyntaxError, "oversized guest subset" if entries.bytesize >= 65536
      end
      return source if entries.empty?
      source.b.sub(match[1]) { "<!DOCTYPE #{name} [#{entries}]>".b }
    end
  end

  class EntityReference
    def initialize(document, name)
      raise TypeError, "expected document" unless Document === document
      @name = String(name)
      raise ArgumentError, "invalid entity name" unless /\A(?:#(?:x[0-9a-fA-F]+|[0-9]+)|[[:alpha:]_:][[:alnum:]_:.\-]*)\z/.match?(@name)
      @document, @node_type, @format = document, ENTITY_REF_NODE, "xml"
      @markup, @text, @attrs = "&#{@name};", "", {}
    end
  end

  class Node
    def internal_subset = document&.internal_subset
    def external_subset = document&.external_subset
  end

  class Document
    def internal_subset
      return @internal_subset if defined?(@internal_subset)
      data = @subset_source && Nokogiri::Native.subset(@subset_source, @format == "html")
      @internal_subset = data && DTD.new(self, *data, @subset_source, @subset_root)
    end

    attr_reader :external_subset

    def create_internal_subset(name, external_id, system_id)
      raise RuntimeError, "document already has an internal subset" if internal_subset
      @emit_subset = true
      @internal_subset = DTD.new(self, *Nokogiri::Native.new_dtd(name, external_id, system_id, nil))
    end

    def create_external_subset(name, external_id, system_id)
      raise RuntimeError, "document already has an external subset" if external_subset
      @external_subset = DTD.new(self, *Nokogiri::Native.new_dtd(name, external_id, system_id, nil))
    end

    def create_entity(name, type = nil, external_id = nil, system_id = nil, content = nil)
      [name, external_id, system_id, content].compact.each do |value|
        raise TypeError, "expected a String" unless String === value
        raise ArgumentError, "string contains null byte" if value.include?("\0")
      end
      raise TypeError, "expected an Integer" unless type.nil? || Integer === type
      dtd = internal_subset or raise RuntimeError, "document has no internal subset"
      args = [name, type || EntityDecl::INTERNAL_GENERAL, external_id, system_id, content]
      data = Nokogiri::Native.new_dtd(dtd.name, dtd.external_id, dtd.system_id, args)
      dtd.add_declaration(*data.fetch(3).fetch(0))
    end

    # Only a sibling in the guest filesystem may supply a DTD. libxml
    # receives bytes with no base URI and no external loading flags.
    def load_guest_subset
      dtd = internal_subset
      file = dtd&.system_id
      return unless file
      data = GuestSubset.declarations(dtd.name, @url, file)
      return unless data
      data[1], data[2] = dtd.external_id, file
      @external_subset = DTD.new(self, *data)
    rescue SystemCallError
      nil
    end
    private :load_guest_subset
  end

  class ElementContent
    attr_reader :name, :prefix, :type, :occur

    def self.from_rows(document, rows)
      return unless rows
      stack = []
      rows.reverse_each do |row|
        stack << (row && new(document, row, stack.pop, stack.pop))
      end
      stack.first
    end

    def initialize(document, row, left, right)
      @document, @c1, @c2 = document, left, right
      @name, @prefix, @type, @occur = row
    end

    private

    attr_reader :c1, :c2
  end

  class ElementDecl
    attr_reader :element_type, :prefix, :content, :attribute_nodes

    def initialize(fields)
      @element_type, @prefix, rows = fields
      @content = ElementContent.from_rows(document, rows)
      @attribute_nodes = []
    end
  end

  class AttributeDecl
    attr_reader :attribute_type, :default, :enumeration, :element_name

    def initialize(fields)
      @attribute_type, @default, @enumeration, @element_name = fields
    end
  end

  class EntityDecl
    INTERNAL_GENERAL = 1
    EXTERNAL_GENERAL_PARSED = 2
    EXTERNAL_GENERAL_UNPARSED = 3
    INTERNAL_PARAMETER = 4
    EXTERNAL_PARAMETER = 5
    INTERNAL_PREDEFINED = 6
    attr_reader :entity_type, :external_id, :system_id, :original_content, :content

    def initialize(fields)
      @entity_type, @external_id, @system_id, @original_content, @content = fields
      @text = @content
    end
  end

  class DTD
    attr_reader :external_id, :system_id, :attributes, :notations, :entities, :elements

    def initialize(document, name, external_id, system_id, rows, notes, position, markup, source = nil, root = nil)
      @subset_position = position
      @source, @original_markup = source, root
      @document, @parent, @name, @markup = document, document, name, markup
      @node_type, @format, @attrs = DTD_NODE, "xml", {}
      @external_id, @system_id = external_id, system_id
      @attributes = {}
      @notations = notes.to_h { |row| [row.first, Notation.new(*row)] } unless notes.empty?
      @children = NodeSet.new(document)
      rows.each { |row| add_declaration(*row) }
      if @elements
        @children.grep(AttributeDecl).each do |attr|
          @elements[attr.element_name]&.attribute_nodes&.push(attr)
        end
      end
    end

    def unlink
      if @parent
        key = @parent.internal_subset.equal?(self) ? :@internal_subset : :@external_subset
        @parent.instance_variable_set(key, nil)
        @parent = nil
      end
      self
    end
    alias remove unlink

    def validate(target)
      raise TypeError, "expected an XML document" unless Document === target
      # Preserve entity references while validating an unmodified document.
      # Rebuilding the root from its expanded text changes the nodes validated.
      root = target.root&.to_xml or raise SyntaxError, "missing root"
      errors = if @source && document.equal?(target) && @original_markup == target.instance_variable_get(:@markup)
        Nokogiri::Native.validate_subset(@source, nil)
      else
        Nokogiri::Native.validate_subset(@markup + "<root/>", root)
      end
      errors.map do |message|
        SyntaxError.new(message)
      end
    end

    def add_declaration(type, key, xml, fields)
      raise SyntaxError, "entity already declared" if type == ENTITY_DECL && @entities&.key?(key)
      klass = {ELEMENT_DECL => ElementDecl, ATTRIBUTE_DECL => AttributeDecl, ENTITY_DECL => EntityDecl}.fetch(type)
      node = klass.allocate
      node.instance_variable_set(:@document, @document)
      node.instance_variable_set(:@parent, self)
      node.instance_variable_set(:@node_type, type)
      node.instance_variable_set(:@name, key)
      node.instance_variable_set(:@markup, xml)
      node.instance_variable_set(:@format, "xml")
      node.instance_variable_set(:@attrs, {})
      node.send(:initialize, fields)
      @children << node
      case node
      when ElementDecl then (@elements ||= {})[key] = node
      when AttributeDecl then @attributes[key] = node
      when EntityDecl
        (@entities ||= {})[key] = node unless [EntityDecl::INTERNAL_PARAMETER, EntityDecl::EXTERNAL_PARAMETER].include?(node.entity_type)
      end
      node
    end
  end
end

require_relative "nokogiri/xml/schema"
require_relative "nokogiri/xml/relax_ng"
require_relative "nokogiri/xml/xpath_context"

class Nokogiri::XML::XPathContext
  def initialize(node)
    self.node = node
    @namespaces, @variables = {}, {}
  end

  def node=(node)
    raise TypeError, "expected a Nokogiri node" unless Nokogiri::XML::Node === node
    @node = node
  end

  def register_ns(name, uri)
    uri.nil? ? @namespaces.delete(name) : @namespaces[name] = uri
    self
  end

  def register_variable(name, value)
    value.nil? ? @variables.delete(name) : @variables[name] = value
    self
  end

  def evaluate(expression, handler = nil)
    @node.document.evaluate_xpath(expression, @node.xpath_position,
                                  @namespaces, @variables, @node.instance_variable_get(:@tree) || @node.document,
                                  handler: handler)
  end
end
require_relative "nokogiri/xml/xpath"
require_relative "nokogiri/xml/parse_options"
module Nokogiri::XML
  class Reader
    def self.from_memory(source, url = nil, encoding = nil, options = 0)
      reader = create(source, url, encoding, options)
      bytes = String.try_convert(source) || raise(TypeError, "expected XML string")
      bytes = GuestSubset.prepare(bytes, url, options)
      if (options & ParseOptions::NOENT) != 0 && bytes.include?("<!DOCTYPE")
        bytes = Document.read_memory(bytes, url, encoding, options).instance_variable_get(:@markup)
      end
      reader.instance_variable_set(:@input, bytes.dup.freeze)
      reader
    end

    def self.from_io(source, url = nil, encoding = nil, options = 0)
      if options & (ParseOptions::DTDLOAD | ParseOptions::NOENT) != 0
        bytes = source.read(1048577)
        raise SyntaxError, "oversized reader input" if bytes && bytes.bytesize > 1048576
        reader = from_memory(bytes, url, encoding, options)
        reader.instance_variable_set(:@source, source)
        return reader
      end
      reader = create(source, url, encoding, options)
      reader.instance_variable_set(:@input, "".b)
      reader.send(:read_chunk, 4)
      reader
    end

    def self.create(source, url, encoding, options)
      raise ArgumentError, "input cannot be nil" if source.nil?
      allowed = ParseOptions::DEFAULT_XML | ParseOptions::NOWARNING | ParseOptions::DTDATTR |
                ParseOptions::DTDLOAD | ParseOptions::NOENT
      raise ArgumentError, "unsupported XML reader options" unless (options & ~allowed).zero?
      allocate.tap do |reader|
        reader.send(:initialize, source, url, encoding)
        reader.instance_variable_set(:@position, 0)
      end
    end
    private_class_method :create

    def read_chunk(size = 4096)
      return false if @input.frozen?
      begin
        chunk = @source.read(size)
      rescue Errno::EAGAIN
        raise unless IO === @source
        IO.select([@source])
        retry
      end
      unless String === chunk && !chunk.empty?
        @input.freeze
        return false
      end
      raise SyntaxError, "oversized reader input" if @input.bytesize + chunk.bytesize > 1048576
      @input << chunk.b
      @rows = nil
      true
    end
    private :read_chunk

    def encoding = @detected_encoding || @encoding
    def outer_xml = reader_markup(1)
    def inner_xml = reader_markup(-1)

    def reader_markup(direction)
      return unless @current
      begin
        Nokogiri::Native.reader_rows(@input, @encoding, direction * @position)
      rescue SyntaxError => error
        retry if read_chunk
        errors << error
        raise
      end
    end
    private :reader_markup

    def read
      loop do
        if !@rows || (@rows.empty? && @more)
          @rows, @more, @parse_error, warning = Nokogiri::Native.reader_rows(@input, @encoding, [@position])
          errors << SyntaxError.new(warning) if warning && @input.frozen?
        end
        break unless @rows.empty?
        next if read_chunk
        raise SyntaxError, "FATAL: #{@parse_error}" if @parse_error
        return @current = nil
      end
      @current = @rows.shift
      @position += 1
      @detected_encoding = @current[17] || @encoding || "UTF-8"
      self
    rescue SyntaxError => error
      raise TypeError, "expected an error array" unless Array === errors
      errors << error
      raise
    end

    def expanded_attributes
      return [] unless @current
      reader_markup(1) if @parse_error || !@input.frozen?
      @current[16]
    end
    private :expanded_attributes

    def attribute(name) = @current && @current[16].assoc(name)&.last
    def attribute_at(index) = @current && index >= 0 && @current[16][index]&.last
    def namespaces = expanded_attributes.select { |k, _| k == "xmlns" || k.start_with?("xmlns:") }.to_h
    def attribute_hash = expanded_attributes.reject { |k, _| k == "xmlns" || k.start_with?("xmlns:") }.to_h

    %i[name local_name namespace_uri prefix node_type depth empty_element? value
       value? lang attribute_count default? xml_version attributes? state base_uri].each_with_index do |field, index|
      initial = 0 if %i[node_type depth attribute_count state].include?(field)
      define_method(field) { @current ? @current[index] : initial }
    end
  end

end
require_relative "nokogiri/xml/reader"
require_relative "nokogiri/xslt"
require_relative "nokogiri/xml/builder"
require_relative "nokogiri/decorators/slop"
require_relative "nokogiri/html4/builder"
require_relative "nokogiri/xml/sax"
require_relative "nokogiri/html4/sax/parser_context"
require_relative "nokogiri/html4/sax/parser"
require_relative "nokogiri/html4/sax/push_parser"
require_relative "nokogiri/html4/entity_lookup"
require_relative "nokogiri/html4/element_description"
require_relative "nokogiri/html4/encoding_reader"

module Nokogiri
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

end

# Use the gem's Ruby APIs for node operations, document parsing and sets.
# The SDK implements the primitives normally registered on those classes.
require_relative "nokogiri/xml/searchable"
module Nokogiri::XML
  Element = Node
  class Node
    remove_const(:SaveOptions)
    alias snapshot_init initialize
    alias snapshot_attributes attributes
    alias node_name name
    def element_children
      @children ? NodeSet.new(document, children.select(&:element?)) : xpath("./*")
    end
    def node_type = @node_type || ELEMENT_NODE
    def blank? = (text? || cdata?) && content.match?(/\A[ \t\r\n]*\z/)
    def pointer_id = @merged_into ? @merged_into.pointer_id : object_id
    def encode_special_chars(string) = Nokogiri::Native.encode_special_chars(string)
    def compare(other)
      raise TypeError unless Nokogiri::XML::Node === other
      return 0 if equal?(other)
      tree = @tree || document
      return -2 unless tree.equal?(other.instance_variable_get(:@tree) || other.document)
      left = @context || path
      right = other.instance_variable_get(:@context) || other.path
      return -2 unless left && right
      document.evaluate_xpath(right, left, {}, {}, tree, compare: true)
    end
    private :compare
    def next_element = adjacent_element(1)
    def previous_element = adjacent_element(-1)
    def adjacent_element(step)
      if path && !@parent
        return at_xpath(step > 0 ? "following-sibling::*[1]" : "preceding-sibling::*[1]")
      end
      siblings = parent&.children
      index = siblings&.index(self)
      return unless index
      while (index += step).between?(0, siblings.size - 1)
        return siblings[index] if siblings[index].element?
      end
      nil
    end
    private :adjacent_element
    def next_sibling = adjacent_node(1)
    def previous_sibling = adjacent_node(-1)
    def adjacent_node(step)
      siblings = @parent&.instance_variable_get(:@children)
      if siblings && (index = siblings.index(self))
        return siblings[index + step] if index + step >= 0
        return nil
      end
      path && at_xpath(step > 0 ? "following-sibling::node()[1]" : "preceding-sibling::node()[1]")
    end
    private :adjacent_node
    def key?(key) = @attrs.key?(key.to_s)
    def get(key) = @attrs[key]
    def set(key, value)
      if @attributes && (existing = @attributes[key])
        return existing.value = value
      end
      @attribute_parts&.delete(key)
      @attrs[key] = value
      refresh_markup
      value
    end

    def unlink
      return @merged_into.unlink if @merged_into
      owner = parent
      return self unless owner
      if Attr === self
        owner.instance_variable_get(:@attribute_parts)&.delete(@qualified_name || name)
        owner.instance_variable_get(:@attrs).delete(@qualified_name || name)
        owner.instance_variable_get(:@attributes)&.delete(@qualified_name || name)
      else
        # A NodeSet can move siblings in sequence. Preserve the children
        # of subsequent elements before their positional paths shift.
        siblings = owner.children
        if element? && @context && (index = siblings.index(self))
          siblings.drop(index + 1).each { |n| n.retain_children if n.element? }
        end
        owner.instance_variable_set(:@children, NodeSet.new(document, siblings.reject { |n| n.equal?(self) }))
      end
      detach_from_tree
      owner.refresh_markup
      self
    end

    def detach_from_tree
      # A node dump includes only local declarations. Remember the missing
      # bindings for XPath without adding them to the serialized subtree.
      @detached_scope = namespace_scopes - namespace_definitions if element? && !document.html?
      @parent = @tree = @context = nil
      if element?
        # Keep the detached subtree searchable without changing Node#document.
        @path = "/*"
        @tree = self
        @nodes = {}
      else
        @path = nil
      end
    end
    protected :detach_from_tree

    def node_name=(value)
      @name = String(value)
      refresh_markup
    end

    def add_namespace_definition(prefix, href)
      owner = element? ? self : parent
      ns = namespace_scopes.find { |decl| decl.prefix == prefix }
      unless ns
        href = String.try_convert(href) || raise(TypeError, "expected namespace URI")
        ns = Namespace.new(document, prefix, href)
        owner.instance_variable_set(:@definitions, owner.namespace_definitions + [ns])
      end
      @namespace = ns if !prefix || !owner.equal?(self)
      owner.refresh_markup
      ns
    end

    def refresh_markup(propagate = true)
      if document? || fragment?
        @root_namespaces = @source_lines = nil
        # The document serializer writes the DTD separately. Including it
        # in the query snapshot as well duplicates it after a DOM edit.
        content_nodes = children.reject { |child| DTD === child }
        @markup = content_nodes.map { |node| node.instance_variable_get(:@markup) }.join
        @nodes = {}
        @positions = nil
        @node_cache = [] if document?
      elsif element?
        @nodes = {} if @tree.equal?(self)
        tag = @namespace&.prefix ? "#{@namespace.prefix}:#{name}" : name
        declarations = namespace_definitions.to_h { |n| [n.prefix ? "xmlns:#{n.prefix}" : "xmlns", n.href] }
        attrs = @attrs
        if Nokogiri::HTML5::Document === document
          declarations.delete("xmlns:xmlns")
          attrs = Nokogiri::Gumbo.snapshot_attributes(@attrs, @attributes).to_h
        end
        @markup = Nokogiri::Native.build_element(tag, declarations.merge(attrs).to_a, children.map { |node| node.instance_variable_get(:@markup) }.join)
      end
      @text = (content_nodes || children).map(&:text).join
      parent&.refresh_markup if propagate && respond_to?(:parent)
    end

    def set_namespace(ns)
      @namespace = ns
      reconcile_namespaces(parent) if element? && ns
      refresh_markup
    end

    def initialize_copy_with_args(source, level, target = nil)
      raise TypeError, "expected a node" unless Node === source
      target ||= source.document
      @document = document? ? self : target
      @parent = @path = @nodes = @attributes = @tree = @context = @positions = nil
      if @merged_into
        @merged_into = nil
        self.native_content = source.content
      end
      @retained = false
      @node_cache = [] if document?
      @attrs = @attrs.dup
      @attribute_parts = @attribute_parts&.dup
      @definitions = @definitions&.dup
      @children = nil
      if level == 0
        @children = NodeSet.new(@document)
        refresh_markup if element? || document?
      elsif !document?
        @children = NodeSet.new(@document, source.children.map do |child|
          child.dup(1, @document).tap { |copy| copy.instance_variable_set(:@parent, self) }
        end)
      end
      @document.decorate(self) unless document?
      self
    end

    # Resolve only explicit, local XIncludes inside the Wasm filesystem.
    # Never hand a guest path to the native libxml loader. Parse the included
    # document without XINCLUDE so a second file cannot request more reads.
    def process_xincludes(options)
      xpath(XINCLUDE_QUERY, XINCLUDE_NAMESPACES).each do |node|
        node.safe_process_xinclude(options)
      end
    end

    def safe_process_xinclude(options)
      owner = parent or raise "XInclude node has no parent"
      href = self["href"].to_s
      base = document.url.to_s
      local = %r{\Afile://(?=/)}
      href = href.sub(local, "")
      base = base.sub(local, "")
      raise SyntaxError, "unsupported XInclude target" if self["xpointer"]
      if href.start_with?("http://", "ftp://")
        path = href
        bytes = GuestResource.fetch(href, options)
      else
        if href.empty? || href.match?(%r{\A(?:[a-zA-Z][a-zA-Z0-9+.-]*:|//)}) ||
            (!href.start_with?("/") && base.match?(%r{\A(?:[a-zA-Z][a-zA-Z0-9+.-]*:|//)}))
          raise SyntaxError, "unsupported XInclude target"
        end
        path = File.expand_path(href, File.dirname(base))
        bytes = File.binread(path, 65536) if File.file?(path)
      end
      unless bytes
        fallback = element_children.find { |child| child.name == "fallback" && child.namespace&.href == namespace&.href }
        raise SyntaxError, "expected guest file" unless fallback
        return replace(fallback.children)
      end
      raise SyntaxError, "oversized XInclude" if bytes.bytesize >= 65536
      bytes.force_encoding(Encoding::UTF_8)
      raise SyntaxError, "expected UTF-8" unless bytes.valid_encoding?
      replacement = case self["parse"]
      when "text" then document.create_text_node(bytes)
      when nil, "xml"
        included = Document.parse(bytes, path, nil, ParseOptions::STRICT | ParseOptions::NONET)
        included.root.dup(1, document)
      else raise SyntaxError, "invalid XInclude parse mode"
      end
      replace(replacement)
    rescue SystemCallError => e
      raise SyntaxError, e.message
    end

    def in_context(input, options)
      return fragment(input).children if document.is_a?(Nokogiri::HTML5::Document)
      options = Integer.try_convert(options) || raise(TypeError, "expected integer options") unless ParseOptions === options
      input = String.try_convert(input) || raise(TypeError, "expected string")
      wrapper = document.html? ? "div" : "root"
      attrs = respond_to?(:namespace_definitions) ? namespaces : {}
      xml = Nokogiri::Native.build_element(wrapper, attrs.to_a, input)
      parsed = document.class.parse(xml, nil, nil, options)
      document.errors.concat(parsed.errors)
      context = document.html? ? parsed.at_xpath("//div") : parsed.root
      return NodeSet.new(document) unless context
      copies = context.children.map do |child|
        copy = child.dup(1, document)
        copy.detach_from_tree if copy.element?
        copy
      end
      NodeSet.new(document, copies)
    end

    def add_child_node(node)
      node = node.text_target if node.text?
      raise ArgumentError, "invalid parent" unless element? || document? || fragment?
      raise RuntimeError, "cycle detected" if equal?(node) || ancestors.include?(node)
      if fragment? && node.parent && !node.parent.fragment?
        # Upstream moves wrapper children one at a time. Read them before
        # the first unlink changes the positions used by relative XPath.
        node.parent.retain_children
      elsif node.path && node.element?
        node.retain_children
      end
      node.unlink
      if node.text? && (last = children.last) && last.text? && last.merge_text(node, 0)
        return last
      end
      children << node
      node.adopt_into(self)
      refresh_markup
      node
    end

    # Rebind retained descendants too, including names qualified before
    # their prefix was in scope (e.g. a subtree created by XML::Builder).
    # A declaration belongs to its element. Reuse the nearest visible
    # binding only when both its prefix and URI match. A shadowed prefix
    # must be declared again, even if an ancestor has the desired URI.
    def reconcile_namespaces(owner)
      inherited = if owner&.element? || owner&.fragment?
        owner.namespace_scopes.to_h { |ns| [ns.prefix, ns] }
      else
        {}
      end
      local = {}
      namespace_definitions.each do |ns|
        next if owner&.element? && inherited[ns.prefix]&.href == ns.href
        local[ns.prefix] = ns.document.equal?(document) ? ns : Namespace.new(document, ns.prefix, ns.href)
      end
      if @namespace && @namespace.prefix != "xml"
        prefix = @namespace.prefix
        binding = local[prefix] || inherited[prefix]
        unless binding && binding.href == @namespace.href
          binding = local[prefix] = Namespace.new(document, prefix, @namespace.href)
        end
        @namespace = binding
      end
      @definitions = local.values
    end
    private :reconcile_namespaces

    def adopt_into(owner)
      owner.document.decorate(self) unless document.equal?(owner.document)
      @parent, @document = owner, owner.document
      @tree = owner.fragment? ? owner : owner.instance_variable_get(:@tree)
      return unless element?
      @detached_scope = nil
      reconcile_namespaces(owner) unless document.html?
      unless @namespace || document.html?
        prefix, sep, local = @name.partition(":")
        prefix = nil if sep.empty?
        @namespace = namespace_scopes.find { |ns| ns.prefix == prefix }
        @namespace ||= owner.namespace if !prefix && owner.element? && document.namespace_inheritance
        @name = local if @namespace && prefix
      end
      @children&.each { |child| child.adopt_into(self) }
      refresh_markup(false) unless document.html?
    end

    def text_target = @merged_into ? @merged_into.text_target : self
    protected :text_target

    def merge_text(node, direction)
      joined = Nokogiri::Native.with_output(content.bytesize + node.content.bytesize) do |buffer|
        Nokogiri::Native.insert_text(content, node.content, direction, buffer)
      end
      return false unless joined
      self.native_content = joined
      node.instance_variable_set(:@merged_into, self)
      node.instance_variable_set(:@document, document)
      true
    end
    protected :merge_text

    def add_next_sibling_node(node) = insert_relative(node, 1)
    def add_previous_sibling_node(node) = insert_relative(node, 0)
    def replace_node(node)
      insert_relative(node, 0, false)
      unlink
    end

    # Materialize a subtree before detaching it from the source snapshot.
    def retain_children
      return if @retained
      children.each { |child| child.retain_children if child.element? }
      @retained = true
    end

    def insert_relative(node, offset, merge = true)
      return text_target.insert_relative(node, offset, merge) if @merged_into
      node = node.text_target if node.text?
      raise ArgumentError, "invalid sibling" if Attr === self || !parent || node.equal?(self)
      raise RuntimeError, "cycle detected" if ancestors.include?(node)
      node.retain_children if node.path && node.element?
      # Resolve the destination while its XPath cache still maps this
      # node to the original wrapper. Unlink may rebuild the same tree.
      owner = parent
      owner.children
      node.unlink
      siblings = owner.children
      index = siblings.index(self)
      raise ArgumentError, "detached sibling" unless index
      return self if merge && text? && node.text? && merge_text(node, offset.zero? ? -1 : 1)
      siblings.insert(index + offset, node)
      node.adopt_into(owner)
      parent.refresh_markup
      node
    end
  end

  class NodeSet
    def unlink
      # Resolve every owner against the same snapshot before the first
      # removal invalidates the XPath cache and sibling positions.
      members = to_a.grep(Node)
      members.each { |node| node.parent&.children }
      members.each(&:unlink)
      self
    end
    def initialize_copy(other)
      super
      document.decorate(self)
    end
    def delete(node)
      raise ArgumentError, "expected node" unless Node === node || Namespace === node
      super
    end
    def push(node)
      raise ArgumentError, "expected node" unless Node === node || Namespace === node
      super(node) unless include?(node)
      self
    end
    %i[| & -].each do |op|
      define_method(op) do |rhs|
        raise ArgumentError, "expected NodeSet" unless NodeSet === rhs
        NodeSet.new(document, to_a.public_send(op, rhs.to_a))
      end
    end
  end
end
require_relative "nokogiri/xml/node"
require_relative "nokogiri/xml/node_set"
require_relative "nokogiri/xml/document"

module Nokogiri
  class XML::NodeSet
    def [](*args)
      value = super
      Array === value ? XML::NodeSet.new(document, value) : value
    end
    alias slice []

    alias wrap_nodes wrap
    def wrap(*args)
      # Capture parent relationships before wrapping an ancestor changes
      # the path used to locate its descendants in the original snapshot.
      each { |node| node.parent&.children if XML::Node === node }
      wrap_nodes(*args)
    end

  end

  class XML::Node
    attr_reader :path
    alias attributes snapshot_attributes

    def initialize(data, format)
      if Hash === data
        snapshot_init(data, format)
      else
        if XML::Node === format && !(XML::Document === format)
          warn "passing a node instead of a document is deprecated"
          format = format.document
        end
        raise ArgumentError, "expected a document" unless XML::Document === format
        @node_type = ELEMENT_NODE
        @document, @name, @text, @attrs = format, data.to_s, "", {}
        @markup = Nokogiri::Native.build_element(@name, [], "")
        @format = format.instance_variable_get(:@format)
        yield self if block_given?
      end
    end
    def content=(value)
      # Detach retained wrappers together. Rebuilding the document for
      # each removed child would make replacing a large sibling list quadratic.
      children.each { |child| child.detach_from_tree } if element?
      @children = XML::NodeSet.new(document)
      add_child_node(XML::Text.new(document, value.to_s))
    end
    def html_standard_serialize(newline, scripting)
      return Nokogiri::Native.attribute_xml(name, @text, true, @boolean) if Nokogiri::XML::Attr === self
      flags = (newline ? 1 : 0) | (scripting ? 2 : 0)
      data = @markup
      if element? && (namespace&.prefix || data.match?(/(?:<|\s)(?:svg|math|xlink):/))
        # A subtree can refer to prefixes declared on a removed ancestor.
        bindings = Nokogiri::Gumbo::NAMESPACES.merge(namespace_scopes.to_h { |n| [n.prefix, n.href] })
        attrs = bindings.map { |prefix, href| [prefix ? "xmlns:#{prefix}" : "xmlns", href] }
        data = Nokogiri::Native.build_element("root", attrs, data)
        flags |= 8
      elsif document? && !data.start_with?("<")
        data = "<root>#{data}</root>"
        flags |= 8
      elsif document?
        flags |= 4
      elsif !element?
        flags |= 8
        tag = text? && parent&.element? && !parent.namespace ? parent.name : "root"
        data = Nokogiri::Native.build_element(tag, [], data)
      end
      return "" if data.empty?
      output = Nokogiri::Native.with_output(data.bytesize) do |buffer|
        Nokogiri::Native.html5_output(data, flags, buffer)
      end
      document? && internal_subset ? "<!DOCTYPE #{internal_subset.name}>#{output}" : output
    end

    def prepend_newline?
      element? && Nokogiri::Native.html5_output(@markup, 16, nil)
    end

    def formatted_html(indent, options, whole)
      Native.with_output(@markup.bytesize) do |buffer|
        Native.format_html(@markup, indent, options, [whole, buffer])
      end
    end
    private :formatted_html

    def native_write_to(io, encoding, indent, options)
      return @merged_into.native_write_to(io, encoding, indent, options) if @merged_into
      data = @markup
      if document.html?
        if document? && encoding && !encoding.to_s.casecmp?(@encoding.to_s) && data.match?(/<meta\s/i)
          data = Native.with_output(data.bytesize) do |buffer|
            Native.html_charset(data, encoding.to_s, buffer)
          end || data
        elsif element? && (options & (SaveOptions::AS_XML | SaveOptions::AS_XHTML)) != 0
          data = formatted_html(indent, options, false) || data unless @format == "html5"
        elsif cdata? && %w[script style].include?(parent&.name)
          data = @text
        end
      elsif element? && (options & SaveOptions::AS_HTML) != 0
        data = Native.element_html(data) || data
      end
      if encoding && document.html?
        data = data.encode(encoding, fallback: ->(char) { "&##{char.ord};" })
      elsif encoding
        data = data.encode(encoding)
      end
      io.write(data)
      io
    rescue Encoding::ConverterNotFoundError
      # libxml returns no save context for an unknown encoding.
      raise if Nokogiri::EncodingHandler[encoding]
      io
    end

    def parent
      return @merged_into.parent if @merged_into
      return @parent if defined?(@parent)
      return unless path && document
      @parent = path.count("/") == 1 ? (@tree || document) : at_xpath("..")
    end

    def query_namespaces(args)
      ns = args.pop if Hash === args.last || args.last.nil?
      ns || document.root_namespaces
    end
    private :query_namespaces

    def extract_handler(paths)
      index = paths.index { |arg| !(String === arg || Hash === arg || arg.nil? || Symbol === arg) }
      paths.delete_at(index) if index
    end
    private :extract_handler

    def xpath_position
      @tree.fragment_positions if @tree&.fragment?
      @context || path
    end

    def xpath(*paths)
      handler = extract_handler(paths)
      vars = paths.pop if paths.size >= 3 && (Hash === paths[-2] || paths[-2].nil?) && (Hash === paths.last || paths.last.nil?)
      ns = query_namespaces(paths)
      return XML::NodeSet.new(document) if paths.empty?
      results = paths.map do |expression|
        raise ArgumentError, "expected XPath string" unless String === expression
        document.evaluate_xpath(expression, xpath_position, ns, vars || {}, @tree || document, handler: handler)
      end
      results.size == 1 ? results.first : XML::NodeSet.new(document, results.flatten(1))
    end

    def css(*selectors)
      handler = extract_handler(selectors)
      ns = query_namespaces(selectors)
      paths = if document.xpath_doctype == :html5
        css_rules_to_xpath(selectors, ns)
      else
        selectors.flat_map { |selector| CSS.xpath_for(selector.to_s, prefix: ".//", ns: ns) }
      end
      paths << handler if handler
      xpath(*paths, ns)
    end
    def search(*queries)
      handler = extract_handler(queries)
      vars = queries.pop if queries.size >= 3 && (Hash === queries[-2] || queries[-2].nil?) && Hash === queries.last
      ns = query_namespaces(queries)
      paths = queries.flat_map do |query|
        (query.to_s == "." || query.to_s.start_with?("/", "./", "..")) ? [query.to_s] : CSS.xpath_for(query.to_s, prefix: ".//", ns: ns)
      end
      paths << handler if handler
      vars ? xpath(*paths, ns, vars) : xpath(*paths, ns)
    end
    def at(...) = search(...).first
    def at_xpath(...) = xpath(...).first
    def at_css(...) = css(...).first
    def children
      return @children if @children
      @children = path && element? ? xpath("./node()") : XML::NodeSet.new(document)
      @children.each { |child| child.instance_variable_set(:@parent, self) }
    end
    def first_element_child = element_children.first
    def last_element_child = element_children.last
    def child = children.first
    def namespace_scopes
      scopes = namespace_definitions.dup
      owner = parent
      while owner&.element?
        scopes.concat(owner.namespace_definitions)
        owner = owner.parent
      end
      scopes.concat(owner.namespace_scopes) if owner&.fragment?
      scopes.uniq(&:prefix)
    end
  end


  class XML::Document
    attr_reader :url
    attr_accessor :namespace_inheritance
    def initialize(data = nil, format = "xml")
      @document, @errors, @namespace_inheritance, @decorators = self, [], false, {}
      @node_cache = []
      @node_type = HTML4::Document === self ? HTML_DOCUMENT_NODE : DOCUMENT_NODE
      format = "html" if HTML4::Document === self
      snapshot_init(Hash === data ? data : {"Markup" => "", "Text" => "", "Attrs" => {}}, format)
    end
    def remove_namespaces!
      return self if @markup.empty?
      markup, text = Native.strip_namespaces(@markup)
      raise SyntaxError, "namespace result too large" unless String === markup
      @markup, @text = markup, text
      @children = @positions = @root_namespaces = nil
      @node_cache = []
      @nodes = {}
      self
    end
    def version = @version || "1.0"
    def encoding=(value)
      raise "uninitialized document" unless @document
      @encoding = self.class.parse_string(value)
    end
    def root = @children ? children.find(&:element?) : at_xpath("/*", {})
    def root_namespaces
      if @format == "html5"
        return Gumbo::NAMESPACES.transform_keys { |prefix| "xmlns:#{prefix}" }
      end
      return {} if @format == "html" || !@markup.include?("xmlns")
      @root_namespaces ||= root&.namespaces || {}
    end
    def root=(node)
      if node
        raise ArgumentError, "expected Nokogiri::XML::Node but received #{node.class}" unless XML::Node === node
        raise TypeError, "root must be a Nokogiri::XML::Element" unless node.element?
      end
      root&.unlink
      add_child_node(node) if node
    end
    def name = "document"
    def ancestors = XML::NodeSet.new(self)
    def errors = @errors ||= []
    def children
      return @children if @children
      @children = xpath("/node()")
      # XPath has no DTD axis. Only expose an explicit declaration here,
      # since the HTML parser can synthesize a default subset.
      if (@emit_subset || @subset_source&.match?(/<!DOCTYPE\s/i)) && (subset = internal_subset)
        position = subset.instance_variable_get(:@subset_position)
        @children.insert([position, @children.size].min, subset)
      end
      @children.each { |child| child.instance_variable_set(:@parent, self) }
    end
    def path = "/"


    def native_write_to(io, encoding, indent, options)
      if @xslt_text
        io.write(encoding ? @markup.encode(encoding) : @markup)
        return io
      end
      if @query_dtd && encoding && !@markup.empty?
        # libxml iterates hash-backed DTD declarations in a different
        # order on each parse. Keep one serialization per unchanged input.
        key = [@query_dtd, @markup, encoding.to_s]
        if @saved_subset_key != key
          @saved_subset = Native.save_xml(@query_dtd + @markup, encoding.to_s)
          @saved_subset_key = key.map { |part| part.dup.freeze }
        end
        data = @saved_subset&.dup
        io.write(data) if data
        return io
      end
      if @format == "html5" && (options & XML::Node::SaveOptions::AS_XML) != 0
        data = formatted_html(indent, options, true)
        if data
          data = data.sub(/\A<\?xml[^?]*\?>\n?/) { |decl| decl + internal_subset.to_xml + "\n" } if internal_subset
          io.write(encoding ? data.encode(encoding) : data)
          return io
        end
      end
      if @emit_subset || @subset_source&.match?(/<!DOCTYPE\s/i)
        if (subset = internal_subset)
          header = subset.to_xml + "\n"
          io.write(encoding ? header.encode(encoding) : header)
        end
      end
      if html? && (options & (XML::Node::SaveOptions::AS_XML | XML::Node::SaveOptions::AS_XHTML)) != 0
        data = formatted_html(indent, options, true)
        return super unless data
        io.write(encoding ? data.encode(encoding) : data)
        return io
      end
      return super unless @format == "xml" && !@markup.empty?
      if !encoding && !@emit_subset && !@subset_source && !@markup.include?("&#")
        data = Native.format_xml(@markup, indent, options)
        return super unless String === data
      else
        return super unless encoding
        data = Native.save_xml_options(@markup, encoding.to_s, options)
      end
      io.write(data) if data
      io
    end

    def canonicalize(mode = nil, prefixes = nil, comments = false, &visible)
      mode = 0 if mode.nil?
      raise TypeError, "expected integer mode" unless Integer === mode
      unless prefixes.nil?
        raise TypeError, "expected array of prefixes" unless Array === prefixes
        raise RuntimeError, "prefixes require exclusive C14N" unless mode == 1
      end
      names = (prefixes || []).map { |p| String.try_convert(p) || raise(TypeError, "expected prefix") }
      source = @markup
      if visible
        paths = []
        canonical_paths(self, "", paths, &visible)
        raise RuntimeError, "document changed during canonicalization" unless source.equal?(@markup)
        return "" if paths.empty?
        filter = paths.join(" | ")
      end
      Native.canonicalize(source, [mode, names, !!comments], filter)
    end

    # Build a node-set in the original document so inherited namespaces
    # and xml:lang remain visible to libxml even for a filtered subtree.
    def canonical_paths(parent, path, paths, &visible)
      parent.children.each_with_index do |child, i|
        current = "#{path}/node()[#{i + 1}]"
        selected = visible.call(child, parent)
        paths << current if selected
        next unless child.element?
        # libxml checks the parent of a visible element when deciding
        # whether the element is an apex of the selected subtree.
        visible.call(parent, parent.document? ? nil : parent.parent) if selected
        scopes = child.namespace_scopes
        included = scopes.select { |ns| visible.call(ns, child) }
        if included.size == scopes.size
          paths << "#{current}/namespace::*" unless included.empty?
        else
          included.each do |ns|
            raise ArgumentError, "invalid namespace prefix" if ns.prefix&.include?("'")
            paths << "#{current}/namespace::*[name()='#{ns.prefix}']"
          end
        end
        child.attribute_nodes.each_with_index do |attr, j|
          paths << "#{current}/@*[#{j + 1}]" if visible.call(attr, child)
        end
        canonical_paths(child, current, paths, &visible)
      end
    end
    private :canonical_paths

    def evaluate_xpath(expression, context, namespaces, variables, tree, compare: false, handler: nil)
      source = tree.instance_variable_get(:@markup)
      if tree.fragment?
        if @format == "html"
          source = "<html><body><div>#{source}</div></body></html>"
        else
          declarations = tree.namespace_scopes.map { |ns| [ns.prefix ? "xmlns:#{ns.prefix}" : "xmlns", ns.href] }
          source = declarations.empty? ? "<root>#{source}</root>" : Native.build_element("root", declarations, source)
        end
      elsif tree.element? && (scope = tree.instance_variable_get(:@detached_scope)) && !scope.empty?
        local = tree.namespace_definitions.map(&:prefix)
        attrs = scope.filter_map do |ns|
          [ns.prefix ? "xmlns:#{ns.prefix}" : "xmlns", ns.href] unless local.include?(ns.prefix)
        end
        declarations = Native.build_element("r", attrs, "").delete_prefix("<r").delete_suffix("/>")
        source = source.sub(/\A<[^\s\/>]+/) { |tag| tag + declarations }
      end
      return XML::NodeSet.new(self) if source.empty?
      source = @query_dtd + source if @query_dtd
      bindings = namespaces.map { |k, v| [k.to_s.delete_prefix("xmlns:"), v.to_s] }
      params = variables.map { |k, v| [k.to_s, v.to_s] }
      query = [expression, context == "/" ? nil : context, bindings, params]
      parser = @format == "html5" ? 5 : @format == "html"
      begin
        return Native.compare_nodes(parser, source, query) if compare
        if handler
          query[0] = Native.stage_xpath(expression) if expression.bytesize > 32768
          query << XMLFunctions.new(self, tree, handler: handler, source: source)
          input = source.bytesize > 16384 ? Native.stage_input(source) : source
          result = Native.xpath_functions(parser, input, GrubyExtension::CallbackArray.snapshot(query))
        else
          result = Native.xpath(parser, source, query)
        end
      rescue XML::SyntaxError => e
        raise XML::XPath::SyntaxError, "#{e.message}: #{expression}"
      end
      return result unless result.is_a?(Array)
      if Integer === result.first
        rows = []
        while Integer === result.first
          rows.concat(result.last)
          result = Native.xpath_next(result.first, source)
        end
        result = rows.concat(result)
      end
      wrap_xpath_nodes(result, tree, source)
    end

    # libxml's element-only positions are unambiguous even when prefixes
    # are rebound. Index only materialized children, once per edited tree.
    def index_elements(owner, prefix, index)
      number = 0
      owner.instance_variable_get(:@children)&.each_with_index do |child, i|
        unless child.element?
          child.instance_variable_set(:@context, "#{prefix}/node()[#{i + 1}]") if child.instance_variable_get(:@tree)&.fragment?
          next
        end
        position = "#{prefix}/*[#{number += 1}]"
        child.instance_variable_set(:@context, position)
        index[position] = child
        index_elements(child, position, index)
      end
      index
    end
    private :index_elements

    def wrap_xpath_nodes(result, tree, source)
      cache = tree.instance_variable_get(:@nodes) || tree.instance_variable_set(:@nodes, {})
      detached = !tree.equal?(self)
      nodes = result.map do |name, text, markup, attrs, ns, definitions, line, type, location, position|
        markup = source.byteslice(*markup) if Array === markup
        text = source.byteslice(*text) if Array === text
        next XML::EntityReference.new(self, name) if type == 5
        next self if type == 9 || type == 13
        next XML::Namespace.new(self, *ns) if type == 18
        wrapper = tree.fragment? ? (@format == "html" ? "/html/body/div" : "/root") : nil
        next tree if wrapper && location == wrapper
        next tree if detached && !wrapper && type == 1 && location && location.count("/") == 1
        if position && (wrapper || (!detached && !html? && @children))
          positions = wrapper ? tree.fragment_positions : (@positions ||= index_elements(self, "", {}))
          if (existing = positions&.[](position))
            existing.instance_variable_set(:@path, location)
            next existing
          end
        end
        next cache[location] if location && cache.key?(location)
        if type == 3 || type == 4 || type == 8
          klass = {3 => XML::Text, 4 => XML::CDATA, 8 => XML::Comment}.fetch(type)
          node = klass.new(self, text)
        elsif type == 7
          # Reuse the PI recovered by libxml, including reserved targets
          # that the public constructor correctly refuses to create.
          node = XML::ProcessingInstruction.allocate
          node.send(:snapshot_init, {"Name"=>name, "Text"=>text, "Markup"=>markup, "Attrs"=>{}}, @format)
        elsif type == 2
          node = XML::Attr.new(self, name)
          node.value = text
        else
          attrs.each { |attr| attr[0] = "#{attr[2][0]}:#{attr[0]}" if attr[2]&.first }
          values = attrs.to_h { |key, value, _| [key, Array === value ? source.byteslice(*value) : value] }
          node = XML::Node.new({"Name"=>name, "Text"=>text, "Markup"=>markup, "Attrs"=>values}, @format)
          parts = attrs.filter_map { |key, _, _, items| [key, items] if items }
          node.instance_variable_set(:@attribute_parts, parts.to_h) unless parts.empty?
          node.instance_variable_set(:@attribute_ns, attrs.to_h { |key, _, info| [key, info] })
        end
        node.instance_variable_set(:@tree, tree) if detached
        node.instance_variable_set(:@context, position)
        node.instance_variable_set(:@path, location)
        node.instance_variable_set(:@parent, tree) if wrapper && location&.rpartition("/")&.first == wrapper
        node.instance_variable_set(:@node_type, type)
        if line && line > 0 && tree.equal?(self) && !html?
          line += @prolog_lines || 0
          line = 65535 if @short_lines && line > 65535
        end
        line = @source_lines.fetch(location, line) if @source_lines && !detached
        node.instance_variable_set(:@line, line)
        declarations = definitions.map { |info| XML::Namespace.new(self, *info) }
        node.instance_variable_set(:@definitions, declarations)
        if ns
          declaration = declarations.find { |item| item.prefix == ns.first && item.href == ns.last }
          node.instance_variable_set(:@namespace, declaration || XML::Namespace.new(self, *ns))
        end
        node.instance_variable_set(:@document, self)
        decorate(node)
        if location
          cache[location] = node
          # Like the upstream document tuple, pin wrappers and their
          # declarations for the lifetime of this parsed snapshot.
          unless detached
            @node_cache << node
            @node_cache.concat(declarations)
            @node_cache << node.namespace if node.namespace && !declaration
          end
        end
        node
      end
      # libxml already returns distinct nodes. Calling NodeSet#push for
      # each wrapper would scan all preceding entries on every insertion.
      XML::NodeSet.new(self).concat(nodes)
    end

    def self.parse_string(value)
      return if value.nil?
      string = String.try_convert(value) || raise(TypeError, "expected string")
      raise ArgumentError, "string contains null byte" if string.include?("\0")
      string
    end

    def self.read_io(source, url, encoding, options)
      url, encoding = parse_string(url), parse_string(encoding)
      # EncodingReader retains the first chunk across Document.parse's
      # retry. Other Ruby readers may also require a length argument.
      bytes = "".b
      while (chunk = source.read(8192))
        chunk = String.try_convert(chunk) || raise(TypeError, "expected string from read")
        break if chunk.empty?
        bytes << chunk.b
      end
      read_memory(bytes, url, encoding, options)
    end

    def self.read_memory(source, url, encoding, options)
      html = self <= HTML4::Document
      url, encoding = parse_string(url), parse_string(encoding)
      flags = options.nil? ? 0 : Integer.try_convert(options) || raise(TypeError, "expected integer options")
      recover = options.nil? || (flags & 1) != 0
      source = String.try_convert(source) || raise(TypeError, "expected string")
      # Inspect the declaration as bytes. libxml detects UTF-16 from the
      # original BOM and consumes the full input including embedded NULs.
      source = source.b unless source.encoding.ascii_compatible?
      input = html ? source : XML::GuestSubset.prepare(source, url, flags)
      keep = !html && (flags & XML::ParseOptions::NOENT).zero? && source.include?("<!DOCTYPE")
      markup = text = errors = version = detected = diagnostic = nil
      charset = encoding&.to_s
      buffer = "\0".b * [source.bytesize * 2, 1_048_576].min if source.bytesize >= 32_768
      2.times do |attempt|
        markup, text, errors, version, detected, diagnostic = Native.read_memory(html, input, recover, [charset, buffer, keep, (flags & XML::ParseOptions::DTDATTR) != 0])
        break unless Integer === markup
        if buffer && buffer.bytesize >= markup + text
          text = buffer.byteslice(markup, text).force_encoding("UTF-8")
          markup = buffer.byteslice(0, markup).force_encoding("UTF-8")
          break
        end
        raise XML::SyntaxError, "snapshot size changed during parse" if attempt > 0
        buffer = "\0".b * (markup + text)
      end
      doc = new({"Markup" => markup, "Text" => text, "Attrs" => {}}, html ? "html" : "xml")
      unless html
        # libxml omits the XML declaration and leading whitespace from
        # the snapshot reparsed for XPath. Account for those input lines.
        prolog = source.b[/\A(?:\xEF\xBB\xBF)?(?:<\?xml\s[^?]*\?>)?[ \t\r\n]*/n]
        doc.instance_variable_set(:@prolog_lines, prolog.count("\n"))
        doc.instance_variable_set(:@short_lines, (flags & XML::ParseOptions::BIG_LINES).zero?)
      end
      doc.encoding = encoding || (detected unless html)
      doc.instance_variable_set(:@version, version)
      if html || source.include?("<!DOCTYPE")
        # Reparse the normalized snapshot, not the original (possibly
        # malformed) input. Retain declarations across edits and moves.
        if keep && markup.match?(/&(?!(?:amp|apos|lt|gt|quot);)[[:alpha:]_:]/)
          doc.instance_variable_set(:@query_dtd, Native.subset(input, false)&.last)
        end
        doc.instance_variable_set(:@subset_source, source.dup.freeze)
        doc.instance_variable_set(:@subset_root, markup.dup.freeze) unless html
      end
      doc.instance_variable_set(:@url, url)
      if !html && (flags & (XML::ParseOptions::DTDLOAD | XML::ParseOptions::DTDVALID)) != 0
        doc.send(:load_guest_subset)
      end
      problems = errors.map { |message| XML::SyntaxError.new(message) }
      if diagnostic && problems.first
        line, column, level = diagnostic
        problems.first.instance_variable_set(:@line, line)
        problems.first.instance_variable_set(:@column, column)
        problems.first.instance_variable_set(:@level, level)
      end
      doc.instance_variable_set(:@errors, problems)
      if !html && (flags & XML::ParseOptions::DTDVALID) != 0 && doc.external_subset
        doc.errors.concat(doc.external_subset.validate(doc))
      end
      doc
    end
  end
end


module Nokogiri::XML
  class DocumentFragment
    def self.native_new(document)
      fragment = allocate
      fragment.instance_variable_set(:@document, document)
      fragment.instance_variable_set(:@tree, fragment)
      fragment.instance_variable_set(:@parent, nil)
      fragment.instance_variable_set(:@context, document.html? ? "/*[1]/*[1]/*[1]" : "/*[1]")
      fragment.instance_variable_set(:@node_type, Node::DOCUMENT_FRAG_NODE)
      fragment.instance_variable_set(:@attrs, {})
      fragment.instance_variable_set(:@markup, "")
      fragment.instance_variable_set(:@text, "")
      fragment.instance_variable_set(:@children, NodeSet.new(document))
      fragment
    end
  end
end
require_relative "nokogiri/xml/document_fragment"
require_relative "nokogiri/html4/document"
require_relative "nokogiri/html4/document_fragment"


module Nokogiri::XML
  class DocumentFragment
    # A declaration belongs to a complete document and cannot appear inside
    # the temporary root used by the gem to parse an XML fragment.
    alias parse_fragment initialize
    def initialize(document, input = nil, *args, **options, &block)
      context = options.fetch(:context, args.first)
      @scope = context&.element? ? context.namespace_scopes : []
      input = input.sub(/\A<\?xml\s[^?]*\?>/, "") if String === input
      parse_fragment(document, input, *args, **options, &block)
    end

    # The native query wraps a fragment in an XML root or HTML div.
    # Resolve retained wrappers once per snapshot, after construction.
    def fragment_positions
      @positions ||= document.send(:index_elements, self, @context, {})
    end
    def namespace_scopes = @scope || []
    def path = "?"
  end
end

module Nokogiri::XML::SAX
  class Parser
    def initialize_native
      @native_parser = Nokogiri::Native.method(:sax_parse)
    end
    private :initialize_native

    def parse_events(data, html, encoding, recovery, stream, last, replace)
      raise ArgumentError, "SAX input exceeds 1 MiB" if data.bytesize > 1_048_576
      offset = 0
      loop do
        chunk = data.byteslice(offset, 32768)
        Nokogiri::Native.sax_feed(chunk, offset.zero?)
        offset += chunk.bytesize
        break if offset == data.bytesize
      end
      id, error, paths = @native_parser.call(html, encoding, recovery, [stream, last, replace])
      if paths
        begin
          resources = guest_sax_resources(paths)
          id, error = @native_parser.call(html, encoding, recovery, [id, last, replace, resources])
        rescue Exception
          Nokogiri::Native.sax_close(id)
          raise
        end
      end
      events = []
      while (page = Nokogiri::Native.sax_read)
        # Resolve all slices while the queue still belongs to this call.
        events.concat(decode_sax_values(page))
      end
      [id, error, events]
    end

    # No URL schemes, device files or symlinks. Path lookup stays inside
    # the guest. The native parser never receives a host file descriptor.
    def guest_sax_resources(paths)
      remaining = 4 * 1024 * 1024
      paths.filter_map do |path|
        next if path.empty? || path.match?(/[:\\\0]/) || path.start_with?("//")
        file = File.expand_path(path)
        next unless File.file?(file) && !File.symlink?(file) && File.realpath(file) == file
        data = File.binread(file, [remaining, 1_048_576].min + 1) || +""
        raise Nokogiri::XML::SyntaxError, "SAX resource limit exceeded" if data.bytesize > 1_048_576 || data.bytesize > remaining
        remaining -= data.bytesize
        data.force_encoding("UTF-8")
        next unless data.valid_encoding? && !data.include?("\0") && !data.include?("<!DOCTYPE")
        [path, data.sub(/\A<\?xml\s+[^?]*\?>/, "")]
      rescue SystemCallError
        nil
      end
    end
    private :guest_sax_resources

    def decode_sax_values(value)
      case value
      when Array
        value.map! { |v| decode_sax_values(v) }
      when Integer
        data = "".b
        while (chunk = Nokogiri::Native.sax_text(value, data.bytesize))
          data << chunk
        end
        data.force_encoding("UTF-8")
      else
        value
      end
    end
    private :decode_sax_values

    def dispatch_events(events, replace)
      events.each do |event, position, args|
        next if replace && event == "reference" && args[1]
        yield position if block_given?
        if event == "start_element_namespace"
          args[1].map! do |attr|
            attr[3] = attr[3].gsub("&#38;", "&") if replace && attr[3]
            Parser::Attribute.new(*attr)
          end
        end
        document.public_send(event, *args)
      end
    end
  end

  class ParserContext
    attr_accessor :recovery, :replace_entities
    attr_reader :line, :column

    class << self
      def native_memory(input, encoding)
        unless String === input
          raise TypeError, "wrong argument type #{input.nil? ? "nil" : input.class} (expected String)"
        end
        raise "input string cannot be empty" if input.empty?
        allocate.tap { |ctx| ctx.send(:initialize, input, encoding) }
      end

      def native_io(input, encoding)
        raise TypeError, "argument expected to respond to :read" unless input.respond_to?(:read)
        allocate.tap { |ctx| ctx.send(:initialize, input, encoding) }
      end

      def native_file(path, encoding)
        require "stringio"
        data = File.binread(path, 1_048_577) || "".b
        raise ArgumentError, "SAX input exceeds 1 MiB" if data.bytesize > 1_048_576
        if data.start_with?("\x1f\x8b".b)
          require "zlib"
          data = Zlib::GzipReader.wrap(StringIO.new(data)) { |gz| gz.read(1_048_577) || "" }
        end
        native_io(StringIO.new(data), encoding)
      end
    end

    def initialize(input, encoding)
      @source = input
      @encoding = encoding&.name
      @recovery = @replace_entities = false
    end

    def parse_with(parser)
      raise ArgumentError, "expected a SAX parser" unless Parser === parser
      html = Nokogiri::HTML4::SAX::ParserContext === self
      stream = offset = 0
      loop do
        if String === @source
          chunk = @source.byteslice(offset, 8192)
          offset += chunk.bytesize
          last = offset == @source.bytesize
        else
          chunk = @source.read(8192) || ""
          last = chunk.empty?
        end
        stream, error, events = parser.parse_events(chunk, html, @encoding, recovery, stream, last, replace_entities)
        parser.dispatch_events(events, replace_entities) do |position|
          @line, @column = position.split(":").map!(&:to_i)
        end
        break if last || error
      end
      nil
    ensure
      Nokogiri::Native.sax_close(stream) if stream && stream != 0
    end
  end

  module NativePush
    def options
      check_parser
      @options
    end

    def options=(value)
      check_parser
      @options = Integer(value)
    end

    def replace_entities
      check_parser
      @replace_entities
    end

    def replace_entities=(value)
      check_parser
      @replace_entities = !!value
    end

    private

    def check_parser
      raise "Uninitialized #{self.class} struct" unless @sax_parser
    end

    def initialize_native(parser, filename, encoding = nil)
      @stream = @options = 0
      @replace_entities = false
      @native_encoding = encoding
    end

    def native_write(chunk, last)
      check_parser
      raise @error if @error
      raise Nokogiri::XML::SyntaxError, "parser already finished" if @finished
      html = Nokogiri::HTML4::SAX::PushParser === self
      recovery = (options & Nokogiri::XML::ParseOptions::RECOVER) != 0
      @stream, message, events = @sax_parser.parse_events(chunk || "", html, @native_encoding, recovery, @stream, last, replace_entities)
      @finished = last
      @error = Nokogiri::XML::SyntaxError.new(message) if message
      @sax_parser.dispatch_events(events, replace_entities)
      raise @error if @error
      self
    end
  end

  PushParser.include(NativePush)
  Nokogiri::HTML4::SAX::PushParser.include(NativePush)
end


module Nokogiri::XML
  # No host DNS, redirects, proxies or host network grants. Even when
  # NONET is cleared, only an existing VM-local listener is eligible.
  module GuestResource
    module_function

    def open_port(port)
      return unless defined?(TCPServer)
      listener = BasicSocket::BINDINGS[:tcp][port]
      return unless TCPServer === listener && !listener.closed?
      address = Addrinfo.tcp("127.0.0.1", port)
      stream = TCPSocket.allocate
      stream.__send__(:connect_pair, listener, Addrinfo.tcp("127.0.0.1", rand(49152..65535)), address, TCPSocket)
      stream
    end

    def fetch(url, options)
      return unless (options.to_i & ParseOptions::NONET).zero?
      match = %r{\A(http|ftp)://(127\.0\.0\.1|localhost)(?::([0-9]{1,5}))?(/[^\x00-\x20\x7f#]*)?\z}.match(url)
      return unless match
      scheme, host, port, path = match.captures
      port = port ? port.to_i : (scheme == "http" ? 80 : 21)
      path ||= "/"
      return if path.bytesize > 4096 || !(1..65535).cover?(port)
      stream = open_port(port) or return
      return ftp(stream, path) if scheme == "ftp"
      stream.write("GET #{path} HTTP/1.0\r\nHost: #{host}:#{port}\r\nConnection: close\r\n\r\n")
      raw = stream.read(81920) or return
      headers, separator, body = raw.partition("\r\n\r\n")
      return if separator.empty?
      length = headers[/^Content-Length: *([0-9]+)/i, 1]
      return if length && length.to_i != body.bytesize
      return unless headers.bytesize < 16384 && headers.match?(/\AHTTP\/1\.[01] 200\b/) &&
                    !headers.match?(/^Transfer-Encoding:/i) && body.bytesize < 65536
      body
    rescue IOError, SystemCallError, NotImplementedError
      nil
    ensure
      stream&.close
    end

    # Passive anonymous FTP. The data port must also be local to the VM.
    def ftp(stream, path)
      return unless stream.gets("\n", 1024)&.start_with?("220 ")
      stream.write("USER anonymous\r\n")
      response = stream.gets("\n", 1024)
      if response&.start_with?("331 ")
        stream.write("PASS guest@localhost\r\n")
        response = stream.gets("\n", 1024)
      end
      return unless response&.start_with?("230 ")
      stream.write("TYPE I\r\n")
      return unless stream.gets("\n", 1024)&.start_with?("200 ")
      stream.write("EPSV\r\n")
      port = stream.gets("\n", 1024)&.[](/\A229 .*\(\|\|\|(\d{1,5})\|\)/, 1)
      return unless port && (1..65535).cover?(port.to_i)
      data = open_port(port.to_i) or return
      stream.write("RETR #{path}\r\n")
      return unless stream.gets("\n", 1024)&.match?(/\A1(?:25|50) /)
      bytes = data.read(65536)
      bytes if bytes && bytes.bytesize < 65536
    ensure
      data&.close
    end
  end

  class Schema
    def self.from_document(document, options = ParseOptions::DEFAULT_SCHEMA)
      unless Document === document
        raise TypeError, "expected a Nokogiri::XML::Document" unless Node === document
        warn "Passing a Node as the first parameter to Schema.from_document is deprecated. Please pass a Document instead."
        document = document.document
      end
      allocate.tap { |schema| schema.send(:initialize_schema, document, options) }
    end

    private

    # Keep an immutable XML snapshot in the VM. The native call owns the
    # compiled grammar and releases it before returning to the guest.
    def initialize_schema(document, options)
      @parse_options = options || ParseOptions::DEFAULT_SCHEMA
      imports = {}
      root = schema_snapshot(document, {}, 0, imports).freeze
      @schema_xml = imports.empty? ? root : [root, *imports.flatten].freeze
      @errors = check_schema(nil)
    end

    def schema_snapshot(document, visited, depth, imports)
      xml = document.instance_variable_get(:@markup).to_s.dup
      return xml if is_a?(RelaxNG) || !xml.include?("schemaLocation")
      ns = {"xsd" => "http://www.w3.org/2001/XMLSchema"}
      # Keep imports separate. libxml must validate namespace boundaries,
      # including two branches importing the same schema.
      document.xpath("/xsd:schema/xsd:import[@schemaLocation]", ns).each do |directive|
        href = directive["schemaLocation"].to_s
        base = document.url.to_s
        remote = %r{\A[a-zA-Z][a-zA-Z0-9+.-]*:(?:[a-zA-Z]+:)?//}
        if (href.match?(remote) || base.match?(remote)) && !href.start_with?("file:") && !base.start_with?("file:")
          raise SyntaxError, "invalid schema import" if depth >= 8 || visited.size >= 16
          url = href.match?(remote) ? href : base.sub(%r{[^/]*\z}, "") + href
          raise SyntaxError, "recursive schema import" if visited[url]
          key = nil
          if (input = GuestResource.fetch(url, @parse_options))
            key = "import-#{Random.urandom(12).unpack1('H*')}.xsd"
            visited[url] = :import
            child = Document.parse(input, url, nil, ParseOptions::NONET)
            imports[key] = schema_snapshot(child, visited, depth + 1, imports).freeze
          end
          xml = Nokogiri::Native.schema_import(xml, href, key)
          next
        end
        unless href.match?(/\A[A-Za-z0-9_-][A-Za-z0-9_.-]{0,254}\z/) &&
            !base.match?(/[:\\]/) && !base.start_with?("//") &&
            !directive["xml:base"] && !document.root["xml:base"]
          raise SyntaxError, "invalid or external schema import"
        end
        path = File.expand_path(href, File.dirname(base))
        next if imports.key?(href) && visited[path] == :import
        if visited[path] || depth >= 8 || visited.size >= 16 ||
            !File.file?(path) || File.symlink?(path) || File.realpath(path) != path
          raise SyntaxError, "invalid or external schema import"
        end
        visited[path] = :import
        input = File.binread(path, 65536)
        raise SyntaxError, "invalid schema import" unless input && input.bytesize <= 65535
        child = Document.parse(input, path, nil, ParseOptions::NONET)
        imports[href] = schema_snapshot(child, visited, depth + 1, imports).freeze
      rescue SystemCallError
        raise SyntaxError, "invalid or external schema import"
      end
      document.xpath("/xsd:schema/xsd:include", ns).each do |directive|
        href = directive["schemaLocation"].to_s
        base = document.url.to_s
        if href.empty? || href.start_with?("/") || href.match?(/[:\\?#]/) ||
            base.match?(/[:\\]/) || base.start_with?("//") || depth >= 8 || visited.size >= 16 ||
            directive["xml:base"] || document.root["xml:base"]
          raise SyntaxError, "invalid or external schema include"
        end
        path = File.expand_path(href, File.dirname(base))
        unless !visited[path] && File.file?(path) && !File.symlink?(path) && File.realpath(path) == path
          raise SyntaxError, "invalid or external schema include"
        end
        visited[path] = true
        input = File.binread(path, 65536)
        if !input || input.bytesize > 65535 || input.include?("<!DOCTYPE")
          raise SyntaxError, "invalid or external schema include"
        end
        child = Document.parse(input, path, nil, ParseOptions::NONET)
        xml = Nokogiri::Native.schema_include(xml, href, schema_snapshot(child, visited, depth + 1, imports))
      rescue SystemCallError
        raise SyntaxError, "invalid or external schema include"
      end
      xml
    end

    def validate_document(document)
      check_schema(document.instance_variable_get(:@markup).to_s)
    end

    def validate_file(path)
      check_schema(File.binread(path), file: path)
    end

    def check_schema(input, file: nil)
      Nokogiri::Native.schema_check(is_a?(RelaxNG), @schema_xml, input).map do |message, path, domain, code, level, line, column|
        SyntaxError.new(message).tap do |error|
          error.instance_variable_set(:@path, path) unless file
          error.instance_variable_set(:@file, file) if file
          error.instance_variable_set(:@domain, domain)
          error.instance_variable_set(:@code, code)
          error.instance_variable_set(:@level, level)
          error.instance_variable_set(:@line, line)
          error.instance_variable_set(:@column, column)
        end
      end
    end
  end
end

class Nokogiri::XML::ProcessingInstruction
  def initialize(document, name, content)
    raise ArgumentError, "expected a document" unless Nokogiri::XML::Document === document
    @document, @name, @text = document, name.to_s, content.to_s
    @node_type, @format, @attrs = PI_NODE, "xml", {}
    @markup = Nokogiri::Native.pi_markup(@name, @text)
    yield self if block_given?
  end
end

module Nokogiri
  class XMLFunctions
    def initialize(document, tree, handler: nil, modules: {}, source: nil)
      @source = source
      @document, @tree, @handler, @modules = document, tree, handler, modules
      @instances = {}
      @methods = {}
    end

    def __xml_lookup(uri, name)
      handler = @handler
      if !handler && @modules.key?(uri)
        handler = (@instances[uri] ||= @modules.fetch(uri).new)
      end
      return false unless handler && handler.respond_to?(name)
      return false if Object.public_method_defined?(name)
      @methods[[uri, name]] = handler.public_method(name)
      true
    end

    def __xml_args(values)
      (@pending ||= []).concat(values)
      nil
    end

    def __xml_call(uri, name, args)
      if @pending
        args = @pending.concat(args)
        @pending = nil
      end
      warn "Invoking custom handler functions without a namespace is deprecated" unless uri
      indices = {}.compare_by_identity
      values = args.each_with_index.map do |arg, i|
        next arg unless Array === arg
        set = @document.wrap_xpath_nodes(arg, @tree, @source)
        @document.decorate(set)
        set.each_with_index { |node, j| indices[node] = [i, j] }
        set
      end
      result = @methods.fetch([uri, name]).call(*values)
      response = case result
      when true, false then [1, result]
      when Numeric then [2, result.to_f]
      when String then [3, result]
      when XML::NodeSet, Array, XML::Node
        nodes = XML::Node === result ? [result] : result
        [4, nodes.map { |node| indices.fetch(node) { raise TypeError, "node outside XML function arguments" } }]
      else
        raise RuntimeError, "Invalid return type"
      end
      GrubyExtension::CallbackArray.snapshot(response)
    end
  end

  module XSLT
    def self.register(uri, klass)
      (@functions ||= {})[String(uri)] = klass
    end

    def self.function_bindings(document)
      return if !@functions || @functions.empty?
      XMLFunctions.new(document, document, modules: @functions.dup)
    end
  end

  class XSLT::Stylesheet
    def self.parse_stylesheet_doc(document)
      raise ArgumentError, "expected XML document" unless XML::Document === document
      source = document.instance_variable_get(:@markup).dup.freeze
      Native.stylesheet(source, nil, [], 0)
      new(source)
    rescue ArgumentError => error
      raise RuntimeError, error.message
    end

    def initialize(source)
      @stylesheet = source
    end

    def transform(document, params = [])
      params = params.to_a.flatten if Hash === params
      params ||= []
      raise TypeError, "expected an array or hash" unless Array === params
      params = params.map { |v| String.try_convert(v) || raise(TypeError) }
      data, encoding, html, snapshot, changed = execute(document, params, 0)
      replace_unwrapped_input(document, changed) if changed
      markup, text, plain = snapshot
      raise RuntimeError, "oversized stylesheet result" unless String === markup
      klass = html ? HTML4::Document : XML::Document
      result = klass.new({"Markup" => markup, "Text" => text, "Attrs" => {}}, html ? "html" : "xml")
      result.encoding = encoding
      if plain
        result.instance_variable_set(:@xslt_text, true)
        nodes = XML::NodeSet.new(result)
        unless markup.empty?
          child = XML::Text.new(result, text)
          child.instance_variable_set(:@markup, markup)
          child.instance_variable_set(:@parent, result)
          nodes << child
        end
        result.instance_variable_set(:@children, nodes)
      end
      # Retain exact xsl:output bytes (including text and non-UTF-8 output)
      # only while the result tree remains unchanged.
      result.instance_variable_set(:@xslt_output, [@stylesheet, markup.dup.freeze, data.force_encoding(encoding)])
      result
    end

    def serialize(document)
      cached = document.instance_variable_get(:@xslt_output)
      return cached.last.dup if cached && cached[0] == @stylesheet && cached[1] == document.instance_variable_get(:@markup)
      data, encoding = execute(document, [], 2)
      data.force_encoding(encoding)
    end

    private

    def execute(document, params, op)
      raise ArgumentError, "expected a Nokogiri document" unless XML::Document === document
      input = document.instance_variable_get(:@markup)
      subset = document.instance_variable_get(:@query_dtd)
      input = subset + input if subset
      mode = document.html? ? op + 1 : op
      functions = XSLT.function_bindings(document) if op.zero?
      if functions
        Native.stylesheet_functions(@stylesheet, input, GrubyExtension::CallbackArray.snapshot(params),
                                     GrubyExtension::CallbackArray.snapshot([mode, functions]))
      else
        Native.stylesheet(@stylesheet, input, params, mode)
      end
    end

    def replace_unwrapped_input(document, snapshot)
      nodes = document.instance_variable_get(:@nodes)
      return if nodes&.values&.any? { |node| node.text? && node.blank? }
      markup, text = snapshot
      return unless String === markup
      document.instance_variable_set(:@markup, markup)
      document.instance_variable_set(:@text, text)
      document.instance_variable_set(:@nodes, {})
      document.instance_variable_set(:@children, nil)
    end
  end
end

module Nokogiri::HTML5
  class DocumentFragment < Nokogiri::HTML4::DocumentFragment
    def children
      @children ||= xpath("./node()")
    end

    # Evaluate against the fragment wrapper in a single XPath pass. Running
    # the same query for each top-level node would reparse the entire input.
    def css(...)
      Nokogiri::XML::Node.instance_method(:css).bind_call(self, ...)
    end
  end
end
