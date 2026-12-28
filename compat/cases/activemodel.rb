require 'active_model'

class Item
  include ActiveModel::Model
  attr_accessor :name
  validates :name, presence: true
end
raise 'unexpected result' unless !Item.new.valid? && Item.new(name: 'tea').valid?
