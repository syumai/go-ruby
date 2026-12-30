class Message < ActiveRecord::Base
  encrypts :body
  validates :body, presence: true
  has_one_attached :document
  has_rich_text :description
end
