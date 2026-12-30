class ResumeJob < ActiveJob::Base
  def perform
    File.open("/data/completed", "a") { |f| f.puts("resumed") }
  end
end
