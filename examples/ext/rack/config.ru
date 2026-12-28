require "demo"
run ->(_env) { [200, { "content-type" => "text/plain" }, [Demo.twice(21).to_s]] }
