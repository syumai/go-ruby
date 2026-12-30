# Adapter for the Rails helpers that would otherwise require Loofah/libxml2.
require "go_services"
module Rails
  module HTML
    class Sanitizer
      def self.html5_support? = false
      def self.best_supported_vendor = self
      def self.full_sanitizer = FullSanitizer
      def self.safe_list_sanitizer = SafeListSanitizer
      def self.link_sanitizer = LinkSanitizer
    end

    class SafeListSanitizer
      def self.allowed_tags
        %w[a abbr acronym address b big blockquote br cite code dd del dfn div dl dt em h1 h2 h3 h4 h5 h6 hr i img ins kbd li mark ol p pre samp small span strong sub sup time tt ul var]
      end
      def self.allowed_attributes
        %w[abbr alt cite class datetime height href lang name src title width xml:lang]
      end
      def sanitize(html, options = {})
        return if html.nil?
        raise NotImplementedError, "custom scrubbers are unavailable" if options[:scrubber] || !(options.keys - [:attributes, :tags, :scrubber]).empty?
        GoServices.request(op: "sanitize", tags: options[:tags]&.to_a,
                           attributes: options[:attributes]&.to_a, html: html.to_s).fetch("text")
      end
      def sanitize_css(_style) = ""
    end

    class FullSanitizer
      def sanitize(html, options = {})
        return if html.nil?
        GoServices.request(op: "strip", html: html.to_s).fetch("text")
      end
    end

    class LinkSanitizer < SafeListSanitizer
      def sanitize(...)
        super&.gsub(%r{</?a(?:\s[^>]*)?>}i, "")
      end
    end
  end
  HTML4 = HTML
  Html = HTML
end
