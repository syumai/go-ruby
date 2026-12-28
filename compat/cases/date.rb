require 'date'

raise 'leap year' unless Date.iso8601('2024-02-28').next_day.day == 29
