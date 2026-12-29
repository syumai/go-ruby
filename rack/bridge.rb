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

  def self.call(input, payload)
    env = JSON.parse(input.unpack1('m0'))
    env['rack.input'] = StringIO.new(payload.unpack1('m0'))
    env['rack.errors'] = $stderr
    response = []
    env['rack.response_finished'] = []
    status, headers, body = @app.call(env)
    begin
      data = +''.b
      body.each do |part|
        raise 'Response too large' if part.bytesize > 16 * 1024 * 1024 - data.bytesize
        data << part.b
      end
      headers.each { |k, values| Array(values).each { |v| response << [k,v] } }
      metadata = [JSON.generate(status: status, headers: response)].pack('m0')
      metadata << ':' << [data].pack('m0')
    ensure
      body.close if body.respond_to?(:close)
      env['rack.response_finished'].reverse_each { |cb| cb.call(env, status, headers, $!) }
    end
  end
end
