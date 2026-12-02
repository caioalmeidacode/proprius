package hardware

import "testing"

func TestReadCPUID(t *testing.T) {
	c := readCPUID()
	if !hasCPUID {
		t.Skip("no cpuid")
	}
	if c.Vendor == "" || c.Brand == "" || len(c.Features) == 0 {
		t.Fatalf("cpuid incomplete: %+v", c)
	}
	t.Logf("%s | %s | fam %X model %X step %d | %v", c.Vendor, c.Brand, c.Family, c.Model, c.Stepping, c.Features)
}
