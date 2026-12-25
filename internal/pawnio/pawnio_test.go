package pawnio

import (
	"bytes"
	"testing"
)

func TestRequestLayout(t *testing.T) {
	b := request("ioctl_read_smn", []uint64{0x59800, 1 << 40})
	if len(b) != 48 || !bytes.HasPrefix(b, []byte("ioctl_read_smn\x00")) {
		t.Fatalf("%x", b)
	}
	if !bytes.Equal(b[32:40], []byte{0, 0x98, 5, 0, 0, 0, 0, 0}) || b[45] != 1 {
		t.Fatalf("%x", b[32:])
	}
	if long := request("a_function_name_longer_than_the_field", nil); long[31] != 0 {
		t.Fatal("name not terminated")
	}
}

func TestModuleHasTheFunctions(t *testing.T) {
	for _, f := range []string{"ioctl_read_smn", "ioctl_read_msr"} {
		if !bytes.Contains(AMDFamily17, []byte(f)) {
			t.Errorf("%s missing from the module", f)
		}
	}
}
