require 'action_controller'

raise 'unexpected result' unless ActionController::Parameters.new(id: 3, secret: 5).permit(:id).to_h.keys == ['id']
