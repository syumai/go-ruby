package ruby_test

import "testing"

func TestLegacyEncodingAcrossEvaluations(t *testing.T) {
	s := session(t)
	r, err := s.Eval(t.Context(), `
		converter = Encoding::Converter.new("CP1258", "UTF-8")
		converter.convert([0xf5].pack("C")).empty?
	`)
	if err != nil || r.Value != "true" {
		t.Fatal(r, err)
	}
	r, err = s.Eval(t.Context(), `
		GC.start
		word = converter.convert([0xd2].pack("C")) + converter.finish
		word == "ở" && word.encode("Windows-1258").bytes == [0xf5, 0xd2] &&
		  "שלום".encode("ISO-8859-8-I").encode("UTF-8") == "שלום"
	`)
	if err != nil || r.Value != "true" {
		t.Fatal(r, err)
	}
}
