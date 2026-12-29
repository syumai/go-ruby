require '/.gruby-bundle.rb' if File.file?('/.gruby-bundle.rb')
require 'rubygems'
require 'rack'
require 'rack/builder'
require 'stringio'
require 'json'

module GoRack
  def self.boot(path)
    Dir.chdir(File.dirname(path))
    @app = Rack::Builder.parse_file(File.absolute_path(path))
    nil
  end

  def self.call(input, stream)
    env = JSON.parse(input.unpack1('m0'))
    env['rack.input'] = StringIO.new(File.binread('/.rack-in'))
    env['rack.errors'] = $stderr
    response = []
    env['rack.response_finished'] = []
    status, headers, body = @app.call(env)
    begin
      headers.each { |k, values| Array(values).each { |v| response << [k,v] } }
      File.open('/.rack-out', 'wb') do |out|
        out.sync = true
        out.write(JSON.generate(status: status, headers: response) + "\n")
        size = 0
        body.each do |part|
          size += part.bytesize
          raise 'Response too large' if !stream && size > 16 * 1024 * 1024
          out.write(part)
        end
      end
      nil
    ensure
      body.close if body.respond_to?(:close)
      env['rack.response_finished'].reverse_each { |cb| cb.call(env, status, headers, $!) }
    end
  end
end
