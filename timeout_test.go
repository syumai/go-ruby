package ruby_test

import (
	"testing"

	ruby "github.com/syumai/go-ruby"
)

func TestTimeoutExceptions(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
  require "timeout"
  raise unless Timeout::VERSION.is_a?(String)
  outer = Timeout::ExitException.new("outer")
  begin
    Timeout::Error.handle_timeout("inner") { raise outer }
  rescue Timeout::ExitException => e
    raise unless outer.equal?(e)
  else
    raise "lost foreign exception"
  end
  begin
    Timeout.timeout(0.001, nil, "outer deadline") do
      Timeout.timeout(10) { loop { 1 + 2 } }
    end
    raise "missed deadline"
  rescue Timeout::Error => e
    raise unless e.message == "outer deadline"
  end
  raise if Thread.current[:gruby_timeout]
  begin
    Timeout.timeout(0.001, ArgumentError, "custom") { loop { 1 + 2 } }
    raise "missed custom deadline"
  rescue ArgumentError => e
    raise unless e.message == "custom"
  end
  raise unless Timeout.timeout(0) { |seconds| seconds } == 0
 `, ruby.Config{})
	if err != nil || r.Status != 0 {
		t.Fatal(r, err)
	}
}
