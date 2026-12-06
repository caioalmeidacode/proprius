package hardware

import (
	"strings"
	"testing"
)

const sampleInventory = "\xef\xbb\xbf" + `{"system":{"computer":"DESK","os":"Microsoft Windows 11 Pro","chassis":3,"pcType":1,"secureBoot":true},
"processors":{"name":"AMD Ryzen 7 7800X3D 8-Core Processor","socket":"AM5","cores":8,"threads":16,"maxMHz":4201},
"video":[{"name":"NVIDIA GeForce RTX 4070","vendor":"NVIDIA","driver":"32.0.15.6094","pnp":"PCI\\VEN_10DE&DEV_2786","ram":4293918720},{"name":"AMD Radeon(TM) Graphics","pnp":"PCI\\VEN_1002&DEV_164E","ram":536870912}],
"memory":[{"slot":"DIMM 1","manufacturer":"80CE000080CE","part":"M323R4GA3DB0-CQKOD","capacity":17179869184,"configured":6000,"type":34,"form":8},{"slot":"DIMM 2","manufacturer":"Kingston","capacity":17179869184,"configured":6000,"type":34,"form":8}],
"memoryArray":{"slots":4,"maxKB":201326592},
"disks":{"number":0,"model":"Samsung SSD 990 PRO 2TB","media":"SSD","bus":"NVMe","size":2000398934016,"volumes":{"letter":"C","fs":"NTFS","size":100,"free":50}},
"networks":{"name":"Wi-Fi","description":"Intel(R) Wi-Fi 6E AX211 160MHz","media":"Native 802.11","status":"Up","ipv4":"192.168.0.10/24"},
"monitors":[{"instance":"DISPLAY\\GSM5B7F\\5&1a2b&0&UID4352_0","name":"LG ULTRAGEAR","widthCm":60,"heightCm":34}],
"battery":null,"audio":[{"name":"Realtek Audio"},{"name":"Realtek Audio"}]}`

func TestInventoryDecoding(t *testing.T) {
	var raw rawInventory
	if err := decodeJSON([]byte(sampleInventory), &raw); err != nil {
		t.Fatal(err)
	}
	native := nativeInventory{
		Adapters: []Adapter{{LUID: "luid_0x00000000_0x0000D3E5", Name: "AMD Radeon(TM) Graphics", Dedicated: 512 << 20}, {LUID: "luid_0x00000000_0x0000C1A0", Name: "NVIDIA GeForce RTX 4070", Dedicated: 12 << 30}},
		Displays: []Display{{Device: `\\.\DISPLAY1`, HWID: "GSM5B7F", Width: 2560, Height: 1440, Refresh: 165, Primary: true}},
	}
	inv := buildInventory(raw, native)
	if inv.CPU.Socket != "AM5" || inv.CPU.Cores != 8 || inv.CPU.Threads != 16 {
		t.Fatalf("cpu %+v", inv.CPU)
	}
	if len(inv.GPUs) != 2 || inv.GPUs[0].Name != "NVIDIA GeForce RTX 4070" || inv.GPUs[0].VRAM != 12<<30 || !inv.GPUs[1].Integrated || inv.GPUs[0].Driver == "" {
		t.Fatalf("gpus %+v", inv.GPUs)
	}
	if inv.Memory.Total != 32<<30 || inv.Memory.Modules[0].Manufacturer != "Samsung" || inv.Memory.Type != "DDR5" || inv.Memory.Speed != 6000 {
		t.Fatalf("memory %+v", inv.Memory)
	}
	if len(inv.Disks) != 1 || len(inv.Disks[0].Volumes) != 1 {
		t.Fatalf("disks %+v", inv.Disks)
	}
	if len(inv.Networks) != 1 || !inv.Networks[0].Wireless || len(inv.Networks[0].IPv4) != 1 {
		t.Fatalf("networks %+v", inv.Networks)
	}
	m := inv.Monitors[0]
	if m.Refresh != 165 || m.Diagonal != 27.2 || !m.Primary {
		t.Fatalf("monitor %+v", m)
	}
	if inv.Battery != nil || len(inv.Audio) != 1 || inv.System.Laptop {
		t.Fatalf("battery/audio/system %+v %+v %+v", inv.Battery, inv.Audio, inv.System)
	}
}

func TestNvidiaAndCounters(t *testing.T) {
	g := parseNvidia("NVIDIA GeForce RTX 4070, 52, 37, 2475, 10501, 61.42, 200.00, 30, 2103, 4, 16\r\nNVIDIA X, [N/A], 0, 0, 0, [N/A], [N/A], [N/A], 0, [N/A], [N/A]\r\n")
	if len(g) != 2 || *g[0].Temp != 52 || g[0].PCIe != "PCIe 4.0 x16" || g[1].Temp != nil || g[1].PCIe != "" {
		t.Fatalf("nvidia %+v", g)
	}
	if luidOf("pid_1234_luid_0x00000000_0x0000d3e5_phys_0_eng_0_engtype_3D") != "LUID_0X00000000_0X0000D3E5" {
		t.Fatal("luid parse")
	}
	if _, c, ok := coreIndex("0,7"); !ok || c != 7 {
		t.Fatal("core parse")
	}
	if _, _, ok := coreIndex("0,_Total"); ok {
		t.Fatal("total parsed as core")
	}
	if !strings.EqualFold(pdhNetName("Intel(R) Ethernet #2"), "intel[r] ethernet _2") {
		t.Fatal("net name")
	}
}

func TestEnrichPicksBestTemperatures(t *testing.T) {
	m := &Monitor{slowDisks: map[int]slowDisk{}}
	m.inv = Inventory{GPUs: []GPUInfo{{ID: "g", Name: "NVIDIA GeForce RTX 4070"}}, Disks: []DiskInfo{{Number: 0, Model: "SSD"}}}
	m.setSlow(slowSensors{
		Zones: list[slowZone]{{Name: `ACPI\ThermalZone\TZ00_0`, Celsius: 41}},
		Monitor: &slowMonitor{Source: "LibreHardwareMonitor",
			Hardware: list[slowHardware]{{ID: "/amdcpu/0", Name: "AMD Ryzen 7 7800X3D", Type: "Cpu"}},
			Sensors:  list[slowSensor]{{Parent: "/amdcpu/0", Name: "Core (Tctl/Tdie)", Type: "Temperature", Value: 63.4}, {Parent: "/amdcpu/0", Name: "Package", Type: "Power", Value: 48.2}}},
		Disks: list[slowDisk]{{Number: 0, Temperature: 44, Wear: 2}},
	})
	m.setNvidia(parseNvidia("NVIDIA GeForce RTX 4070, 55, 90, 2700, 10501, 180.5, 200, 60, 8000, 4, 16"))
	l := Live{GPUs: []GPULive{{ID: "g"}}, Disks: []DiskLive{{Number: 0}}}
	m.enrich(&l)
	if l.CPU.Temp == nil || *l.CPU.Temp != 63.4 || l.CPU.TempSource != "LibreHardwareMonitor" || l.CPU.Power == nil {
		t.Fatalf("cpu %+v", l.CPU)
	}
	if l.GPUs[0].Temp == nil || *l.GPUs[0].Temp != 55 || l.GPUs[0].Usage != 90 {
		t.Fatalf("gpu %+v", l.GPUs[0])
	}
	if l.Disks[0].Temp == nil || *l.Disks[0].Temp != 44 {
		t.Fatalf("disk %+v", l.Disks[0])
	}
	if len(l.Sensors) < 4 {
		t.Fatalf("sensors %+v", l.Sensors)
	}
}

func TestMergeGPUsDropsUnnamedAdapters(t *testing.T) {
	got := mergeGPUs(nil, []Adapter{{LUID: "a", Name: "NVIDIA GeForce GTX 1660", Dedicated: 6 << 30}, {LUID: "b", Shared: 16 << 30}})
	if len(got) != 1 || got[0].ID != "a" {
		t.Fatalf("%+v", got)
	}
}
