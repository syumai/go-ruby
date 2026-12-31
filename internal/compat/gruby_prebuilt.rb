# Only accept up-to-date build products in the guest. Never evaluate recipes.
require "json"
require "digest/sha2"

module GrubyPrebuilt
  MANIFEST = ".gruby-make.json"

  def self.verify(directory, target = nil)
    spec = JSON.parse(File.binread(File.join(directory, MANIFEST)))
    expected = spec.fetch("target")
    raise LoadError, "unexpected mkmf target" if target && target != expected
    files = spec.fetch("files")
    paths = Dir.chdir(directory) { Dir["*.c", "*.h", "*.rb", "Makefile", "*.so"].sort }
    required = ["extconf.rb", "Makefile", "#{expected}.so"]
    unless paths == files.keys.sort && (required - paths).empty?
      raise LoadError, "changed extension file set"
    end
    files.each do |name, sha|
      path = File.join(directory, name)
      raise LoadError, "stale extension input #{name}" unless Digest::SHA256.hexdigest(File.binread(path)) == sha
    end
    true
  end
end
