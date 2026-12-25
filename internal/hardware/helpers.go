package hardware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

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

func luidKey(high, low uint32) string {
	return fmt.Sprintf("LUID_0X%08X_0X%08X", high, low)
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
