package hardware

import (
	"bytes"
	"encoding/json"
	"runtime"
	"sort"
	"strings"
)

type list[T any] []T

func (l *list[T]) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	switch {
	case bytes.Equal(b, []byte("null")):
		*l = nil
		return nil
	case len(b) > 0 && b[0] == '[':
		var v []T
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		*l = v
		return nil
	}
	var one T
	if err := json.Unmarshal(b, &one); err != nil {
		return err
	}
	*l = list[T]{one}
	return nil
}

type rawInventory struct {
	System      *SystemInfo        `json:"system"`
	Processors  list[rawProcessor] `json:"processors"`
	Video       list[rawVideo]     `json:"video"`
	Memory      list[MemoryModule] `json:"memory"`
	MemoryArray *rawMemoryArray    `json:"memoryArray"`
	Board       *BoardInfo         `json:"board"`
	TPM         *TPMInfo           `json:"tpm"`
	Disks       list[DiskInfo]     `json:"disks"`
	Networks    list[NetInfo]      `json:"networks"`
	Monitors    list[rawMonitor]   `json:"monitors"`
	Battery     *BatteryInfo       `json:"battery"`
	Audio       list[AudioInfo]    `json:"audio"`
}

type SystemInfo struct {
	Computer       string    `json:"computer"`
	User           string    `json:"user"`
	OS             string    `json:"os"`
	Version        string    `json:"version"`
	DisplayVersion string    `json:"displayVersion"`
	Build          string    `json:"build"`
	UBR            int       `json:"ubr"`
	Arch           string    `json:"arch"`
	InstallDate    string    `json:"installDate"`
	Manufacturer   string    `json:"manufacturer"`
	Model          string    `json:"model"`
	PCType         int       `json:"pcType"`
	Chassis        list[int] `json:"chassis"`
	Firmware       string    `json:"firmware"`
	SecureBoot     *bool     `json:"secureBoot"`
	Laptop         bool      `json:"laptop"`
}

type rawProcessor struct {
	Name           string `json:"name"`
	Manufacturer   string `json:"manufacturer"`
	Socket         string `json:"socket"`
	Cores          int    `json:"cores"`
	Threads        int    `json:"threads"`
	MaxMHz         int    `json:"maxMHz"`
	Caption        string `json:"caption"`
	Virtualization bool   `json:"virtualization"`
	Voltage        int    `json:"voltage"`
}

type rawVideo struct {
	Name       string `json:"name"`
	Vendor     string `json:"vendor"`
	Driver     string `json:"driver"`
	DriverDate string `json:"driverDate"`
	PNP        string `json:"pnp"`
	Processor  string `json:"processor"`
	RAM        uint64 `json:"ram"`
	Status     string `json:"status"`
}

type rawMemoryArray struct {
	Slots int    `json:"slots"`
	MaxKB uint64 `json:"maxKB"`
}

type rawMonitor struct {
	Instance     string `json:"instance"`
	Name         string `json:"name"`
	Manufacturer string `json:"manufacturer"`
	Product      string `json:"product"`
	Serial       string `json:"serial"`
	Year         int    `json:"year"`
	WidthCm      int    `json:"widthCm"`
	HeightCm     int    `json:"heightCm"`
}

type Cache struct {
	Level int    `json:"level"`
	Kind  string `json:"kind"`
	Size  uint64 `json:"size"`
	Count int    `json:"count"`
	Ways  int    `json:"ways"`
	Line  int    `json:"line"`
}

type Topology struct {
	Cores   int     `json:"cores"`
	Threads int     `json:"threads"`
	PCores  int     `json:"pCores"`
	ECores  int     `json:"eCores"`
	Caches  []Cache `json:"caches"`
}

type CPUInfo struct {
	CPUID
	Topology
	Name                  string `json:"name"`
	Socket                string `json:"socket"`
	BaseMHz               int    `json:"baseMHz"`
	Packages              int    `json:"packages"`
	VirtualizationEnabled bool   `json:"virtualizationEnabled"`
	Voltage               int    `json:"voltage"`
}

type GPUInfo struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Vendor     string  `json:"vendor"`
	Driver     string  `json:"driver"`
	DriverDate string  `json:"driverDate"`
	PNP        string  `json:"pnp"`
	VRAM       uint64  `json:"vram"`
	SharedMem  uint64  `json:"sharedMem"`
	Integrated bool    `json:"integrated"`
	MaxFanRPM  uint32  `json:"maxFanRPM"`
	TempMax    float64 `json:"tempMax"`
}

type MemoryModule struct {
	Slot         string `json:"slot"`
	Bank         string `json:"bank"`
	Manufacturer string `json:"manufacturer"`
	Part         string `json:"part"`
	Serial       string `json:"serial"`
	Capacity     uint64 `json:"capacity"`
	Speed        int    `json:"speed"`
	Configured   int    `json:"configured"`
	Type         int    `json:"type"`
	Form         int    `json:"form"`
	Voltage      int    `json:"voltage"`
	Width        int    `json:"width"`
	TypeName     string `json:"typeName"`
	FormName     string `json:"formName"`
}

type MemoryInfo struct {
	Total    uint64         `json:"total"`
	Slots    int            `json:"slots"`
	MaxSize  uint64         `json:"maxSize"`
	Type     string         `json:"type"`
	Speed    int            `json:"speed"`
	Channels string         `json:"channels"`
	Modules  []MemoryModule `json:"modules"`
}

type BoardInfo struct {
	Manufacturer string `json:"manufacturer"`
	Product      string `json:"product"`
	Version      string `json:"version"`
	Serial       string `json:"serial"`
	BIOSVendor   string `json:"biosVendor"`
	BIOSVersion  string `json:"biosVersion"`
	BIOSDate     string `json:"biosDate"`
	SMBIOS       string `json:"smbios"`
}

type TPMInfo struct {
	Spec         string `json:"spec"`
	Manufacturer string `json:"manufacturer"`
	Version      string `json:"version"`
	Enabled      bool   `json:"enabled"`
}

type Volume struct {
	Letter string `json:"letter"`
	Label  string `json:"label"`
	FS     string `json:"fs"`
	Size   uint64 `json:"size"`
	Free   uint64 `json:"free"`
}

type DiskInfo struct {
	Number         int          `json:"number"`
	Model          string       `json:"model"`
	Serial         string       `json:"serial"`
	Firmware       string       `json:"firmware"`
	Size           uint64       `json:"size"`
	Media          string       `json:"media"`
	Bus            string       `json:"bus"`
	Health         string       `json:"health"`
	Spindle        uint64       `json:"spindle"`
	Temperature    int          `json:"temperature"`
	TemperatureMax int          `json:"temperatureMax"`
	Wear           int          `json:"wear"`
	PowerOnHours   int          `json:"powerOnHours"`
	ReadErrors     int64        `json:"readErrors"`
	WriteErrors    int64        `json:"writeErrors"`
	Volumes        list[Volume] `json:"volumes"`
}

type NetInfo struct {
	Name        string       `json:"name"`
	Description string       `json:"description"`
	MAC         string       `json:"mac"`
	Status      string       `json:"status"`
	Speed       uint64       `json:"speed"`
	Media       string       `json:"media"`
	Driver      string       `json:"driver"`
	Provider    string       `json:"provider"`
	IPv4        list[string] `json:"ipv4"`
	IPv6        list[string] `json:"ipv6"`
	Gateway     string       `json:"gateway"`
	Wireless    bool         `json:"wireless"`
}

type Display struct {
	Device  string `json:"device"`
	HWID    string `json:"hwid"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	Refresh int    `json:"refresh"`
	Bits    int    `json:"bits"`
	Primary bool   `json:"primary"`
	Adapter string `json:"adapter"`
}

type MonitorInfo struct {
	Name         string  `json:"name"`
	Manufacturer string  `json:"manufacturer"`
	Product      string  `json:"product"`
	Serial       string  `json:"serial"`
	Year         int     `json:"year"`
	WidthCm      int     `json:"widthCm"`
	HeightCm     int     `json:"heightCm"`
	Diagonal     float64 `json:"diagonal"`
	Width        int     `json:"width"`
	Height       int     `json:"height"`
	Refresh      int     `json:"refresh"`
	Bits         int     `json:"bits"`
	Primary      bool    `json:"primary"`
	Adapter      string  `json:"adapter"`
	Active       bool    `json:"active"`
}

type BatteryInfo struct {
	Name          string `json:"name"`
	Chemistry     int    `json:"chemistry"`
	ChemistryName string `json:"chemistryName"`
	Design        uint64 `json:"design"`
	Full          uint64 `json:"full"`
	Cycles        int    `json:"cycles"`
	Manufacturer  string `json:"manufacturer"`
	Serial        string `json:"serial"`
	Voltage       int    `json:"voltage"`
}

type AudioInfo struct {
	Name         string `json:"name"`
	Manufacturer string `json:"manufacturer"`
	Status       string `json:"status"`
}

type Inventory struct {
	Ready    bool          `json:"ready"`
	Error    string        `json:"error,omitempty"`
	Admin    bool          `json:"admin"`
	System   SystemInfo    `json:"system"`
	CPU      CPUInfo       `json:"cpu"`
	GPUs     []GPUInfo     `json:"gpus"`
	Memory   MemoryInfo    `json:"memory"`
	Board    BoardInfo     `json:"board"`
	TPM      *TPMInfo      `json:"tpm"`
	Disks    []DiskInfo    `json:"disks"`
	Networks []NetInfo     `json:"networks"`
	Monitors []MonitorInfo `json:"monitors"`
	Battery  *BatteryInfo  `json:"battery"`
	Audio    []AudioInfo   `json:"audio"`
}

var memoryTypes = map[int]string{20: "DDR", 21: "DDR2", 22: "DDR2 FB", 24: "DDR3", 26: "DDR4", 27: "LPDDR", 28: "LPDDR2", 29: "LPDDR3", 30: "LPDDR4", 34: "DDR5", 35: "LPDDR5"}

var memoryForms = map[int]string{8: "DIMM", 12: "SO-DIMM", 13: "SRIMM", 21: "BGA", 23: "LGA"}

var jedec = map[string]string{
	"80CE": "Samsung", "00CE": "Samsung", "CE00": "Samsung", "80AD": "SK hynix", "00AD": "SK hynix", "AD00": "SK hynix",
	"802C": "Micron", "002C": "Micron", "2C00": "Micron", "859B": "Crucial", "059B": "Crucial", "04CD": "G.Skill",
	"0198": "Kingston", "8198": "Kingston", "029E": "Corsair", "829E": "Corsair", "04CB": "ADATA", "84CB": "ADATA",
	"04EF": "Team Group", "84EF": "Team Group", "0443": "Ramaxel", "8551": "Qimonda", "017A": "Apacer", "857F": "Kingmax",
	"0597": "Patriot", "8C4F": "Lexar", "0C4F": "Lexar", "8A76": "Netac", "0A76": "Netac", "8313": "Kingtiger",
}

var chemistry = map[int]string{3: "Chumbo-ácido", 4: "Níquel-cádmio", 5: "Níquel-hidreto metálico", 6: "Íon de lítio", 7: "Zinco-ar", 8: "Polímero de lítio"}

func memoryVendor(raw string) string {
	s := strings.ToUpper(strings.TrimSpace(raw))
	if s == "" {
		return ""
	}
	if len(s) >= 4 {
		if v, ok := jedec[s[:4]]; ok {
			return v
		}
	}
	return strings.TrimSpace(raw)
}

func laptopChassis(c []int, pcType int) bool {
	if pcType == 2 {
		return true
	}
	for _, t := range c {
		switch t {
		case 8, 9, 10, 11, 14, 30, 31, 32:
			return true
		}
	}
	return false
}

func normalizeName(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), " ")
}

func buildInventory(raw rawInventory, native nativeInventory) Inventory {
	inv := Inventory{Ready: true, Admin: native.Admin}
	if raw.System != nil {
		inv.System = *raw.System
		inv.System.Laptop = laptopChassis(raw.System.Chassis, raw.System.PCType)
	}

	cpu := CPUInfo{CPUID: native.CPUID, Topology: native.Topology}
	cpu.Name = cpu.Brand
	cpu.Packages = len(raw.Processors)
	if cpu.Packages == 0 {
		cpu.Packages = 1
	}
	if len(raw.Processors) > 0 {
		p := raw.Processors[0]
		if cpu.Name == "" {
			cpu.Name = p.Name
		}
		cpu.Socket, cpu.BaseMHz, cpu.VirtualizationEnabled, cpu.Voltage = p.Socket, p.MaxMHz, p.Virtualization, p.Voltage
		if cpu.Cores == 0 {
			for _, q := range raw.Processors {
				cpu.Cores += q.Cores
				cpu.Threads += q.Threads
			}
		}
	}
	if cpu.Threads == 0 {
		cpu.Threads = runtime.NumCPU()
	}
	if native.BaseMHz > 0 {
		cpu.BaseMHz = native.BaseMHz
	}
	inv.CPU = cpu

	inv.GPUs = mergeGPUs(raw.Video, native.Adapters)

	mem := MemoryInfo{Modules: []MemoryModule{}}
	for _, m := range raw.Memory {
		m.Manufacturer = memoryVendor(m.Manufacturer)
		m.TypeName = memoryTypes[m.Type]
		m.FormName = memoryForms[m.Form]
		mem.Total += m.Capacity
		mem.Modules = append(mem.Modules, m)
		if mem.Type == "" {
			mem.Type = m.TypeName
		}
		if m.Configured > mem.Speed {
			mem.Speed = m.Configured
		}
	}
	if raw.MemoryArray != nil {
		mem.Slots, mem.MaxSize = raw.MemoryArray.Slots, raw.MemoryArray.MaxKB*1024
	}
	switch n := len(mem.Modules); {
	case n >= 4 && n%2 == 0, n == 2:
		mem.Channels = "Dual channel"
	case n == 1:
		mem.Channels = "Single channel"
	}
	if mem.Type == "DDR5" || mem.Type == "LPDDR5" {
		mem.Channels = ""
	}
	if mem.Total == 0 {
		mem.Total = native.TotalMemory
	}
	inv.Memory = mem

	if raw.Board != nil {
		inv.Board = *raw.Board
	}
	inv.TPM = raw.TPM

	inv.Disks = []DiskInfo{}
	for _, d := range raw.Disks {
		if d.Volumes == nil {
			d.Volumes = list[Volume]{}
		}
		inv.Disks = append(inv.Disks, d)
	}
	sort.Slice(inv.Disks, func(i, j int) bool { return inv.Disks[i].Number < inv.Disks[j].Number })

	inv.Networks = []NetInfo{}
	for _, n := range raw.Networks {
		m := strings.ToLower(n.Media + " " + n.Description)
		n.Wireless = strings.Contains(m, "802.11") || strings.Contains(m, "wireless") || strings.Contains(m, "wi-fi") || strings.Contains(m, "wifi")
		if n.IPv4 == nil {
			n.IPv4 = list[string]{}
		}
		if n.IPv6 == nil {
			n.IPv6 = list[string]{}
		}
		inv.Networks = append(inv.Networks, n)
	}
	sort.SliceStable(inv.Networks, func(i, j int) bool { return inv.Networks[i].Status == "Up" && inv.Networks[j].Status != "Up" })

	inv.Monitors = mergeMonitors(raw.Monitors, native.Displays)

	if raw.Battery != nil && (raw.Battery.Design > 0 || raw.Battery.Name != "") {
		b := *raw.Battery
		b.ChemistryName = chemistry[b.Chemistry]
		inv.Battery = &b
	}
	inv.Audio = []AudioInfo{}
	seen := map[string]bool{}
	for _, a := range raw.Audio {
		if !seen[a.Name] {
			seen[a.Name] = true
			inv.Audio = append(inv.Audio, a)
		}
	}
	return inv
}

func mergeGPUs(video []rawVideo, adapters []Adapter) []GPUInfo {
	out := []GPUInfo{}
	used := map[int]bool{}
	for _, a := range adapters {
		g := GPUInfo{ID: a.LUID, Name: a.Name, VRAM: a.Dedicated, SharedMem: a.Shared, MaxFanRPM: a.MaxFanRPM, TempMax: a.TempMax}
		for i, v := range video {
			if !used[i] && normalizeName(v.Name) == normalizeName(a.Name) {
				used[i] = true
				g.Vendor, g.Driver, g.DriverDate, g.PNP = v.Vendor, v.Driver, v.DriverDate, v.PNP
				if g.VRAM == 0 {
					g.VRAM = v.RAM
				}
				break
			}
		}
		if g.Name != "" {
			out = append(out, g)
		}
	}
	if len(out) == 0 {
		for _, v := range video {
			out = append(out, GPUInfo{ID: v.PNP, Name: v.Name, Vendor: v.Vendor, Driver: v.Driver, DriverDate: v.DriverDate, PNP: v.PNP, VRAM: v.RAM})
		}
	}
	for i := range out {
		if out[i].Vendor == "" {
			out[i].Vendor = gpuVendor(out[i].Name, out[i].PNP)
		}
		out[i].Integrated = integratedGPU(out[i])
	}
	sort.SliceStable(out, func(i, j int) bool { return !out[i].Integrated && out[j].Integrated })
	return out
}

func integratedGPU(g GPUInfo) bool {
	n := strings.ToLower(g.Name)
	for _, suffix := range []string{"radeon(tm) graphics", "radeon graphics", "arc(tm) graphics", "uhd graphics", "iris(r) xe graphics", "hd graphics"} {
		if strings.HasSuffix(n, suffix) {
			return true
		}
	}
	return g.VRAM > 0 && g.VRAM <= 512<<20
}

func gpuVendor(name, pnp string) string {
	p := strings.ToUpper(pnp)
	n := strings.ToLower(name)
	switch {
	case strings.Contains(p, "VEN_10DE"), strings.Contains(n, "nvidia"), strings.Contains(n, "geforce"):
		return "NVIDIA"
	case strings.Contains(p, "VEN_1002"), strings.Contains(n, "radeon"), strings.Contains(n, "amd"):
		return "AMD"
	case strings.Contains(p, "VEN_8086"), strings.Contains(n, "intel"):
		return "Intel"
	}
	return ""
}

func hwidOf(instance string) string {
	parts := strings.Split(instance, `\`)
	if len(parts) >= 2 {
		return strings.ToUpper(parts[1])
	}
	return ""
}

func mergeMonitors(raw []rawMonitor, displays []Display) []MonitorInfo {
	out := []MonitorInfo{}
	used := map[int]bool{}
	for _, m := range raw {
		mi := MonitorInfo{Name: m.Name, Manufacturer: m.Manufacturer, Product: m.Product, Serial: m.Serial, Year: m.Year, WidthCm: m.WidthCm, HeightCm: m.HeightCm}
		hw := hwidOf(m.Instance)
		for i, d := range displays {
			if !used[i] && d.HWID == hw {
				used[i] = true
				mi.Width, mi.Height, mi.Refresh, mi.Bits, mi.Primary, mi.Adapter, mi.Active = d.Width, d.Height, d.Refresh, d.Bits, d.Primary, d.Adapter, true
				break
			}
		}
		if mi.Name == "" {
			mi.Name = "Monitor " + m.Product
		}
		if m.WidthCm > 0 && m.HeightCm > 0 {
			mi.Diagonal = diagonalInches(m.WidthCm, m.HeightCm)
		}
		out = append(out, mi)
	}
	for i, d := range displays {
		if !used[i] {
			out = append(out, MonitorInfo{Name: "Tela " + strings.TrimPrefix(d.Device, `\\.\`), Width: d.Width, Height: d.Height, Refresh: d.Refresh, Bits: d.Bits, Primary: d.Primary, Adapter: d.Adapter, Active: true})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Primary != out[j].Primary {
			return out[i].Primary
		}
		return out[i].Active && !out[j].Active
	})
	return out
}
