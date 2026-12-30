require "go_services"

module Nokogiri
  module XML
    class SyntaxError < StandardError; end
    class NodeSet < Array
      def text = map(&:text).join
      alias inner_text text
      def to_html = map(&:to_html).join
      alias to_xml to_html
    end

    class Node
      module SaveOptions
        AS_HTML = 64
      end
      attr_reader :name, :text
      attr_accessor :parent
      def children = (@children ||= NodeSet.new)
      def elements = NodeSet.new(children.reject { |n| n.text? || n.name == "comment" })
      def text? = name == "text"
      def ancestors
        result = NodeSet.new
        node = parent
        while node
          result << node
          node = node.parent
        end
        result
      end
      alias inner_text text
      alias content text
      def initialize(data, format)
        @name, @text, @markup, @attrs = data.values_at("Name", "Text", "Markup", "Attrs")
        @format = format
      end
      def [](key) = @attrs[key.to_s]
      def to_html(save_with: nil) = @markup
      alias to_xml to_html
      alias to_s to_html
      def xpath(path) = query("xpath", path)
      def at_xpath(path) = xpath(path).first
      def css(selector)
        if @format == "xml"
          raise SyntaxError unless /\A[\w.-]+(?:\s+[\w.-]+)*\z/.match?(selector)
          return xpath("//" + selector.split.join("//"))
        end
        query("css", selector)
      end
      def at_css(selector) = css(selector).first
      def search(selector) = selector.start_with?("/", "./") ? xpath(selector) : css(selector)
      def at(selector) = search(selector).first
      private
      def query(mode, selector)
        result = GoServices.request(op: "dom", html: @markup, format: @format, mode: mode, selector: selector)
        raise SyntaxError, result["error"] if result["error"]
        nodes = result.fetch("nodes").map do |data|
          node = Node.new(data, @format)
          @document&.decorate(node)
          node
        end
        set = NodeSet.new(nodes)
        @document&.decorate(set)
        set
      end
    end

    class Document < Node
      attr_accessor :encoding
      def initialize(data = {"Markup" => "", "Text" => "", "Attrs" => {}}, format = "xml")
        super(data, format)
        @document = self
        @decorators = {}
      end
      def decorators(type) = (@decorators[type] ||= [])
      def decorate(node)
        @decorators.each do |type, modules|
          modules.each { |mod| node.extend(mod) } if node.is_a?(type)
        end
      end
      def self.parse(source, *args)
        format = self == XML::Document ? "xml" : "html"
        source = source.read if source.respond_to?(:read)
        result = GoServices.request(op: "dom", html: source.to_s, format: format, mode: "document")
        raise SyntaxError, result["error"] if result["error"]
        new(result.fetch("nodes").first, format)
      end
      def root = at_xpath("/*")
    end
    # Read-only fragments. Tree mutation (including Loofah scrubbing)
    # requires a mutable DOM and is intentionally unsupported.
    class DocumentFragment < Node
      def self.parse(source) = new(Document.new, source)
      def initialize(document, source)
        @document = document
        html = document.is_a?(HTML4::Document)
        parsed = html ? HTML4::Document.parse(source) : Document.parse("<fragment>#{source}</fragment>")
        super({"Name" => "#document-fragment", "Text" => parsed.text,
               "Markup" => source, "Attrs" => {}}, html ? "html" : "xml")
        document.decorate(self)
      end
    end
    def self.parse(...) = Document.parse(...)
  end
  module HTML4
    class Document < XML::Document
      def fragment(source) = DocumentFragment.new(self, source)
    end
    class DocumentFragment < XML::DocumentFragment
      def children
        return @children if @children
        data = GoServices.request(op: "dom", html: @markup, format: "html", mode: "fragment")
        raise XML::SyntaxError, data["error"] if data["error"]
        nodes = data.fetch("nodes").map { |row| XML::Node.new(row, "html") }
        @children = XML::NodeSet.new
        data.fetch("parents").each_with_index do |index, i|
          node = nodes.fetch(i)
          node.parent = index < 0 ? self : nodes.fetch(index)
          node.parent.children << node
        end
        @children
      end
      def self.parse(source) = new(Document.new, source)
    end
    def self.parse(...) = Document.parse(...)
  end
  def self.uses_gumbo? = false
  HTML = HTML4
  HTML5 = HTML4
  def self.XML(...) = XML.parse(...)
  def self.HTML(...) = HTML.parse(...)
  def self.HTML5(...) = HTML.parse(...)
  def self.parse(...) = XML.parse(...)
end
