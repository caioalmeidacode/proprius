package fullscreen

import "testing"

func TestLayers(t *testing.T) {
	for in, want := range map[string]struct {
		disabled bool
		left     string
	}{
		"~ DISABLEDXMAXIMIZEDWINDOWEDMODE":              {true, ""},
		"~ DISABLEDXMAXIMIZEDWINDOWEDMODE HIGHDPIAWARE": {true, "~ HIGHDPIAWARE"},
		"$ IgnoreFreeLibrary<x.dll>":                    {false, "$ IgnoreFreeLibrary<x.dll>"},
		"":                                              {false, ""},
	} {
		if layerDisables(in) != want.disabled || withoutFlag(in) != want.left {
			t.Errorf("%q: %v %q", in, layerDisables(in), withoutFlag(in))
		}
	}
}

func TestStore(t *testing.T) {
	read := func(m map[string]uint32) func(string) (uint32, bool) {
		return func(n string) (uint32, bool) { v, ok := m[n]; return v, ok }
	}
	for _, m := range []map[string]uint32{{}, {"GameDVR_FSEBehaviorMode": 2}, {"GameDVR_FSEBehaviorMode": 0, "GameDVR_HonorUserFSEBehaviorMode": 1}} {
		if storeDisables(read(m)) {
			t.Errorf("%v reported as disabled", m)
		}
	}
	for _, m := range []map[string]uint32{{"GameDVR_FSEBehaviorMode": 2, "GameDVR_HonorUserFSEBehaviorMode": 1}, {"GameDVR_FSEBehavior": 2}} {
		if !storeDisables(read(m)) {
			t.Errorf("%v reported as enabled", m)
		}
	}
}
