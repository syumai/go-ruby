require "date"
raise unless RUBY_PLATFORM == "wasm32-wasi" && GRUBY_NATIVE_GEMS.fetch("date") == "3.7.1"
raise unless Date.method(:__native_valid).source_location&.first&.match?(%r{/gruby_entry_[a-f0-9]{64}\.rb$})
raise unless Date.valid_date?(2024, 2, 29) && !Date.valid_civil?(1900, 2, 29)
raise unless !Date.valid_date?(1582, 10, 12) && Date.valid_date?(1582, 10, 12, Date::JULIAN)
raise unless Date.valid_ordinal?(2024, 366) && !Date.valid_ordinal?(2023, 366)
raise unless Date.valid_commercial?(2020, 53, 1) && !Date.valid_commercial?(2021, 53, 1)
raise unless Date.julian_leap?(1900) && !Date.leap?(1900) && Date.gregorian_leap?(2000)
# An explicit reform date dispatches to the original Wasm date_core.
[-1, 0, 1500, 1582, 1600, 1900, 2000, 2024, 9999].each do |year|
  {valid_date?: [[-1, -1], [2, 29], [10, 10], [4, 31]],
   valid_ordinal?: [[-1], [365], [366]],
   valid_commercial?: [[1, 1], [53, 7], [-1, -1]]}.each do |method, cases|
    cases.each do |args|
      expected = Date.public_send(method, year, *args, Date::ITALY)
      raise [method, year, args].inspect unless expected == Date.public_send(method, year, *args)
    end
  end
end
raise unless Date.method(:__native_field).source_location.first.include?("/gruby_entry_")
[Date.new(1582,10,15), Date.new(1752,9,14,Date::ENGLAND), Date.new(2021,1,1),
 Date.new(2024,12,31), DateTime.new(2024,2,29,23,59,0,"-08:00")].each do |dt|
  expected = dt.strftime("%w %j %G %V %u").split.map(&:to_i)
  actual = [dt.wday, dt.yday, dt.cwyear, dt.cweek, dt.cwday]
  raise [dt,expected,actual].inspect unless expected == actual
end
puts "ok #{RUBY_PLATFORM} #{GRUBY_NATIVE_MODE} date 3.7.1 calendar"
