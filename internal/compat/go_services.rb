require "json"
module GoServices
  def self.request(**request)
    File.binwrite('/.service-in', JSON.generate(request))
    JSON.parse(File.binread('/.service-out'))
  ensure
    File.binwrite('/.service-in', '')
  end
end
