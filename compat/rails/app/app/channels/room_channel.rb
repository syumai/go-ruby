class RoomChannel < ActionCable::Channel::Base
  def subscribed
    stream_from "room"
  end

  def speak(data)
    ActionCable.server.broadcast("room", { text: data.fetch("text") })
  end
end
