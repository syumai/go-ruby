ENV["RAILS_ENV"] = "production"
require "rails/all"
require "wasi/active_job"
require "securerandom"
module Inbox
  class Application < Rails::Application
    config.root = "/"
    config.load_defaults 8.1
    config.eager_load = true
    config.secret_key_base = SecureRandom.hex(64)
    config.logger = ActiveSupport::Logger.new($stderr)
    config.active_storage.variant_processor = :disabled
    config.active_storage.service = :local
    config.active_job.queue_adapter = :wasi
    config.action_mailer.delivery_method = :test
    config.cache_store = :memory_store
    config.action_mailbox.incinerate = false
    config.action_dispatch.show_exceptions = :none
    config.active_record.encryption.primary_key = SecureRandom.hex(32)
    config.active_record.encryption.deterministic_key = SecureRandom.hex(32)
    config.active_record.encryption.key_derivation_salt = SecureRandom.hex(32)
  end
end
Rails.application.initialize!

ActiveRecord::Migration.verbose = false
Dir["/vendor/*/db/migrate/*.rb"].each { |file| require file }
[CreateActiveStorageTables, CreateActionMailboxTables, CreateActionTextTables].each { |m| m.migrate(:up) }
ActiveRecord::Base.connection.create_table(:messages) do |t|
  t.string :body
  t.integer :attempts, default: 0
end
