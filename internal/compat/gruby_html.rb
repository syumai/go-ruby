require "cgi/escape"

module Nokogiri
  module HTML4
    # CSS matches refer to existing nodes in document order. Keep references
    # stable until a subtree is replaced, including across duplicate siblings.
    module Tree
      def children
        return @children if @children
        rows = tree_data("")
        @children = XML::NodeSet.new
        nodes = rows.fetch("nodes").map do |row|
          node = Element.new(row, "html")
          @document.decorate(node)
          node
        end
        rows.fetch("parents").each_with_index do |index, i|
          node = nodes.fetch(i)
          node.parent = index < 0 ? self : nodes.fetch(index)
          node.parent.children << node
        end
        @children
      end

      def initialize_copy(original)
        super
        @markup = original.to_html.dup
        @text = original.text.dup
        @children = nil
        @dirty = false
        @document = self if original.is_a?(Document)
      end

      def tree_data(selector)
        mode = is_a?(Document) ? "tree" : "fragment"
        result = GoServices.request(op: "dom", html: to_html, format: "html", mode: mode, selector: selector)
        raise XML::SyntaxError, result["error"] if result["error"]
        result
      end

      def css(selector)
        raise XML::SyntaxError if selector.empty?
        indexes = tree_data(selector).fetch("matches")
        found = XML::NodeSet.new
        unless indexes.empty?
          pending = children.reverse
          i = 0
          until pending.empty?
            node = pending.pop
            found << node if indexes[found.size] == i
            pending.concat(node.children.reverse)
            i += 1
          end
        end
        @document.decorate(found)
        found
      end

      def mark_changed
        @dirty = true
      end

      def to_html(save_with: nil) = @dirty ? children.to_html : @markup
      def to_s = to_html
      def text = @dirty ? children.text : @text
      def inner_html = children.to_html
    end

    class Element < XML::Node
      VOID = %w[area base br col embed hr img input link meta param source track wbr].freeze
      def mark_changed
        @dirty = true
        parent&.mark_changed
      end

      def []=(key, value)
        raise ArgumentError unless /\A[a-zA-Z_:][\w.:-]*\z/.match?(key.to_s)
        @attrs[key.to_s] = value.to_s
        mark_changed
      end

      def remove_attribute(key)
        @attrs.delete(key.to_s)
        mark_changed
      end

      def inner_html = children.to_html
      def inner_html=(html)
        replacements = DocumentFragment.parse(html.to_s).children
        children.each { |node| node.parent = nil }
        children.replace(replacements)
        children.each { |node| node.parent = self }
        mark_changed
      end

      def content=(value)
        if text?
          @text = value.to_s
          @markup = CGI.escapeHTML(@text)
          parent&.mark_changed
        else
          self.inner_html = CGI.escapeHTML(value.to_s)
        end
      end
      alias text= content=

      def replace(html)
        raise ArgumentError, "no parent" unless parent
        replacements = DocumentFragment.parse(html.to_s).children
        replacements.each { |node| node.parent = parent }
        parent.children[parent.children.index(self), 1] = replacements
        parent.mark_changed
        self.parent = nil
        self
      end
      def remove = replace("")
      alias unlink remove
      def matches?(selector)
        DocumentFragment.parse(to_html).css(selector).any? { |node| node.parent.is_a?(DocumentFragment) }
      end
      def css(selector)
        root = ancestors.last
        return super unless root
        root.css(selector).select { |node| node.ancestors.include?(self) }.then { |list| XML::NodeSet.new(list) }
      end
      def text = @dirty ? children.text : @text
      def to_html(save_with: nil)
        return @markup unless @dirty
        attrs = @attrs.map { |key, value| %Q( #{key}="#{CGI.escapeHTML(value)}") }.join
        opening = "<#{name}#{attrs}>"
        VOID.include?(name) ? opening : "#{opening}#{inner_html}</#{name}>"
      end
      def to_s = to_html
    end

    class Document
      include Tree
      def create_element(name, attrs = {})
        raise ArgumentError unless /\A[a-zA-Z][\w:-]*\z/.match?(name.to_s)
        node = Element.new({"Name"=>name.to_s, "Attrs"=>{}, "Text"=>""}, "html")
        attrs.each { |key,value| node[key] = value }
        node.mark_changed
        node
      end
    end
    class DocumentFragment
      include Tree
    end
  end
end
