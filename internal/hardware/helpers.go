package hardware

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
)

const nvidiaQuery = "name,temperature.gpu,utilization.gpu,clocks.gr,clocks.mem,power.draw,power.limit,fan.speed,memory.used,pcie.link.gen.current,pcie.link.width.current"

func numField(s string) *float64 {
	s = strings.TrimSpace(s)
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return &v
}

func parseNvidia(out string) []NvidiaGPU {
	var gpus []NvidiaGPU
	for _, line := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		f := strings.Split(line, ",")
		if len(f) < 11 {
			continue
		}
		g := NvidiaGPU{
			Name: strings.TrimSpace(f[0]), Temp: numField(f[1]), Usage: numField(f[2]), CoreMHz: numField(f[3]),
			MemMHz: numField(f[4]), PowerW: numField(f[5]), PowerMax: numField(f[6]), FanPct: numField(f[7]), MemUsed: numField(f[8]),
		}
		gen, width := strings.TrimSpace(f[9]), strings.TrimSpace(f[10])
		if numField(gen) != nil && numField(width) != nil {
			g.PCIe = "PCIe " + gen + ".0 x" + width
		}
		gpus = append(gpus, g)
	}
	return gpus
}

func decodeJSON(b []byte, v any) error {
	b = bytes.TrimPrefix(bytes.TrimSpace(b), []byte("\xef\xbb\xbf"))
	return json.Unmarshal(b, v)
}

func coreIndex(name string) (int, int, bool) {
	g, c, ok := strings.Cut(name, ",")
	if !ok || strings.HasPrefix(c, "_") {
		return 0, 0, false
	}
	gi, e1 := strconv.Atoi(g)
	ci, e2 := strconv.Atoi(c)
	return gi, ci, e1 == nil && e2 == nil
}

func luidOf(instance string) string {
	i := strings.Index(strings.ToLower(instance), "luid_")
	if i < 0 || len(instance) < i+26 {
		return ""
	}
	return strings.ToUpper(instance[i : i+26])
}

func pdhNetName(s string) string {
	r := strings.NewReplacer("(", "[", ")", "]", "#", "_", "/", "_", `\`, "_")
	return strings.ToLower(r.Replace(s))
}
