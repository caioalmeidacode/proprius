package fullscreen

import "strings"

const disabledFlag = "DISABLEDXMAXIMIZEDWINDOWEDMODE"

func layerDisables(layers string) bool {
	for _, f := range strings.Fields(layers) {
		if strings.EqualFold(f, disabledFlag) {
			return true
		}
	}
	return false
}

func withoutFlag(layers string) string {
	var kept []string
	for _, f := range strings.Fields(layers) {
		if !strings.EqualFold(f, disabledFlag) {
			kept = append(kept, f)
		}
	}
	if len(kept) == 1 && kept[0] == "~" {
		return ""
	}
	return strings.Join(kept, " ")
}

func storeDisables(value func(name string) (uint32, bool)) bool {
	mode, _ := value("GameDVR_FSEBehaviorMode")
	honor, _ := value("GameDVR_HonorUserFSEBehaviorMode")
	behavior, _ := value("GameDVR_FSEBehavior")
	return (mode == 2 && honor == 1) || behavior == 2
}
