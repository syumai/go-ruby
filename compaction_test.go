package ruby_test

import "testing"

func TestCompactionBetweenEvaluations(t *testing.T) {
	s := session(t)
	r, err := s.Eval(t.Context(), `
		require "json"
		rows = Array.new(5000) { |i| {"index" => i} }
		rows.reject! { |row| row["index"].odd? }
		saved = rows.last
		task = Fiber.new { row = saved; Fiber.yield; row }
		task.resume
		GC.verify_compaction_references(double_heap: true, toward: :empty)[:moved].values.sum.positive?
	`)
	if err != nil || r.Value != "true" {
		t.Fatal(r, err)
	}
	r, err = s.Eval(t.Context(), `
		GC.compact
		GC.verify_internal_consistency
		raise unless saved.equal?(task.resume) && rows.last.equal?(saved)
		JSON.parse(JSON.generate(rows)).each_with_index.all? { |row, i| row["index"] == i * 2 }
	`)
	if err != nil || r.Value != "true" {
		t.Fatal(r, err)
	}
}
