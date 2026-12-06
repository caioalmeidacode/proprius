package computer

import "testing"

func TestValidate(t *testing.T) {
	ok := map[string]string{"angelus": "angelus", " Jupiter-2 ": "Jupiter-2", "PC1": "PC1"}
	for in, want := range ok {
		if got, err := Validate(in); err != nil || got != want {
			t.Fatalf("%q: %q %v", in, got, err)
		}
	}
	for _, in := range []string{"", "1234", "-pc", "pc-", "meu pc", "computador-grande", "júpiter", "a.b"} {
		if _, err := Validate(in); err == nil {
			t.Fatalf("%q accepted", in)
		}
	}
}

func TestPending(t *testing.T) {
	if n := pending("ANGELUS", "angelus"); n.Pending != "" {
		t.Fatal(n)
	}
	if n := pending("ANGELUS", "JUPITER"); n.Pending != "JUPITER" {
		t.Fatal(n)
	}
}
