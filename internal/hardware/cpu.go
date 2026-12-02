package hardware

import (
	"encoding/binary"
	"strconv"
	"strings"
)

type CPUID struct {
	Vendor      string   `json:"vendor"`
	Brand       string   `json:"brand"`
	Family      uint32   `json:"family"`
	Model       uint32   `json:"model"`
	Stepping    uint32   `json:"stepping"`
	ExtFamily   uint32   `json:"extFamily"`
	ExtModel    uint32   `json:"extModel"`
	Signature   string   `json:"signature"`
	Features    []string `json:"features"`
	Hybrid      bool     `json:"hybrid"`
	Hypervisor  string   `json:"hypervisor"`
	Virtualizer string   `json:"virtualizer"`
}

func regString(regs ...uint32) string {
	b := make([]byte, 4*len(regs))
	for i, r := range regs {
		binary.LittleEndian.PutUint32(b[i*4:], r)
	}
	return strings.TrimSpace(strings.TrimRight(string(b), "\x00"))
}

func bit(v uint32, n uint) bool { return v&(1<<n) != 0 }

func vendorName(id string) string {
	switch id {
	case "GenuineIntel":
		return "Intel"
	case "AuthenticAMD":
		return "AMD"
	case "HygonGenuine":
		return "Hygon"
	case "CentaurHauls", "  Shanghai  ":
		return "Zhaoxin"
	}
	return id
}

func readCPUID() CPUID {
	var c CPUID
	if !hasCPUID {
		return c
	}
	maxLeaf, b, cx, d := cpuid(0, 0)
	c.Vendor = vendorName(regString(b, d, cx))
	maxExt, _, _, _ := cpuid(0x80000000, 0)
	if maxExt >= 0x80000004 {
		var regs []uint32
		for l := uint32(0x80000002); l <= 0x80000004; l++ {
			a, b, c2, d := cpuid(l, 0)
			regs = append(regs, a, b, c2, d)
		}
		c.Brand = strings.Join(strings.Fields(regString(regs...)), " ")
	}
	a1, _, c1, d1 := cpuid(1, 0)
	c.Stepping = a1 & 0xF
	base := (a1 >> 8) & 0xF
	c.ExtFamily = (a1 >> 20) & 0xFF
	c.ExtModel = (a1 >> 16) & 0xF
	c.Family = base
	if base == 0xF {
		c.Family += c.ExtFamily
	}
	c.Model = (a1 >> 4) & 0xF
	if base == 0x6 || base == 0xF {
		c.Model |= c.ExtModel << 4
	}
	c.Signature = strings.ToUpper(strconv.FormatUint(uint64(a1), 16))

	osAVX, osAVX512 := false, false
	if bit(c1, 27) {
		xa, _ := xgetbv()
		osAVX = xa&0x6 == 0x6
		osAVX512 = xa&0xE6 == 0xE6
	}
	var b7, c7, d7, a71 uint32
	if maxLeaf >= 7 {
		_, b7, c7, d7 = cpuid(7, 0)
		a71, _, _, _ = cpuid(7, 1)
	}
	var ce, de uint32
	if maxExt >= 0x80000001 {
		_, _, ce, de = cpuid(0x80000001, 0)
	}
	feats := []struct {
		name string
		on   bool
	}{
		{"MMX", bit(d1, 23)}, {"SSE", bit(d1, 25)}, {"SSE2", bit(d1, 26)}, {"SSE3", bit(c1, 0)},
		{"SSSE3", bit(c1, 9)}, {"SSE4.1", bit(c1, 19)}, {"SSE4.2", bit(c1, 20)}, {"SSE4A", bit(ce, 6)},
		{"x86-64", bit(de, 29)}, {"NX", bit(de, 20)}, {"POPCNT", bit(c1, 23)}, {"AES", bit(c1, 25)},
		{"PCLMULQDQ", bit(c1, 1)}, {"AVX", bit(c1, 28) && osAVX}, {"FMA3", bit(c1, 12) && osAVX},
		{"F16C", bit(c1, 29)}, {"AVX2", bit(b7, 5) && osAVX}, {"AVX-VNNI", bit(a71, 4) && osAVX},
		{"AVX-512F", bit(b7, 16) && osAVX512}, {"AVX-512BW", bit(b7, 30) && osAVX512},
		{"AVX-512VNNI", bit(c7, 11) && osAVX512}, {"BMI1", bit(b7, 3)}, {"BMI2", bit(b7, 8)},
		{"ADX", bit(b7, 19)}, {"SHA", bit(b7, 29)}, {"VAES", bit(c7, 9)}, {"RDRAND", bit(c1, 30)},
		{"RDSEED", bit(b7, 18)}, {"TSX", bit(b7, 11)}, {"VT-x", bit(c1, 5)}, {"AMD-V", bit(ce, 2)},
	}
	for _, f := range feats {
		if f.on {
			c.Features = append(c.Features, f.name)
		}
	}
	c.Hybrid = bit(d7, 15)
	switch {
	case bit(c1, 5):
		c.Virtualizer = "VT-x"
	case bit(ce, 2):
		c.Virtualizer = "AMD-V"
	}
	if bit(c1, 31) {
		_, hb, hc, hd := cpuid(0x40000000, 0)
		c.Hypervisor = regString(hb, hc, hd)
	}
	return c
}
