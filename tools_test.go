package toolkit

import "testing"

func TestTools_RandomString(t *testing.T) {
	var testTools Tools

	s := testTools.RandomString(3)

	if len(s) != 3 {
		t.Error("Wrong length random String returned")
	}
}
func TestTools_RandomString_Zero(t *testing.T) {
	var testTools Tools
	s := testTools.RandomString(0)
	if s != "" {
		t.Fatalf("want empty string for n=0, got %q", s)
	}
}
