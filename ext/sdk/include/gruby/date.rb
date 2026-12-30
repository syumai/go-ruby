require "gruby_date"
class Date
  {
    valid_date?: [0, 3], valid_civil?: [0, 3], valid_ordinal?: [1, 2],
    valid_commercial?: [2, 3], leap?: [3, 1], gregorian_leap?: [3, 1],
    julian_leap?: [4, 1]
  }.each do |name, (op, count)|
    original = method(name)
    singleton_class.send(:remove_method, name)
    define_singleton_method(name) do |*args|
      y, a, b = args
      if args.length == count && args.all?(Integer) && y.between?(-9999, 9999) &&
          (!a || a.between?(-366, 366)) && (!b || b.between?(-31, 31))
        __native_valid(op, y, a || 0, b || 0)
      else
        original.call(*args)
      end
    end
  end
end

class Date
  %i[wday yday cwyear cweek cwday].each_with_index do |name, field|
    original = instance_method(name)
    remove_method(name)
    define_method(name) do
      day = jd
      reform = start
      if day.between?(0, 5373484) && (reform == ITALY || reform == ENGLAND)
        Date.__native_field(day, reform.to_i, field)
      else
        original.bind_call(self)
      end
    end
  end
end
