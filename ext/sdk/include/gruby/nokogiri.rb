require_relative "../../../nokogiri"
require "gruby_nokogiri"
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

  class XML::Document
    attr_reader :errors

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
