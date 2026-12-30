Rails.application.routes.draw do
  get "thumbnail", to: "messages#thumbnail"
  get "exercise", to: "messages#exercise"
  resources :messages, only: [:index, :create]
end
