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
      attr_reader :name, :text
      alias inner_text text
      alias content text
      def initialize(data, format)
        @name, @text, @markup, @attrs = data.values_at("Name", "Text", "Markup", "Attrs")
        @format = format
      end
      def [](key) = @attrs[key.to_s]
      def to_html = @markup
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
        NodeSet.new(result.fetch("nodes").map { |data| Node.new(data, @format) })
      end
    end

    class Document < Node
      def self.parse(source, *args)
        format = self == XML::Document ? "xml" : "html"
        source = source.read if source.respond_to?(:read)
        result = GoServices.request(op: "dom", html: source.to_s, format: format, mode: "document")
        raise SyntaxError, result["error"] if result["error"]
        new(result.fetch("nodes").first, format)
      end
      def root = at_xpath("/*")
    end
    def self.parse(...) = Document.parse(...)
  end
  module HTML4
    class Document < XML::Document; end
    def self.parse(...) = Document.parse(...)
  end
  HTML = HTML4
  HTML5 = HTML4
  def self.XML(...) = XML.parse(...)
  def self.HTML(...) = HTML.parse(...)
  def self.HTML5(...) = HTML.parse(...)
  def self.parse(...) = XML.parse(...)
end
