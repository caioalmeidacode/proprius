package hardware

import (
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

type Adapter struct {
	LUID      string
	Name      string
	Dedicated uint64
	Shared    uint64
	MaxFanRPM uint32
	TempMax   float64
}

type nativeInventory struct {
	Admin       bool
	CPUID       CPUID
	Topology    Topology
	BaseMHz     int
	TotalMemory uint64
	Adapters    []Adapter
	Displays    []Display
}

type Sensor struct {
	Group  string  `json:"group"`
	Name   string  `json:"name"`
	Kind   string  `json:"kind"`
	Value  float64 `json:"value"`
	Source string  `json:"source"`
}

type CPULive struct {
	Usage      float64   `json:"usage"`
	Cores      []float64 `json:"cores"`
	MHz        float64   `json:"mhz"`
	Temp       *float64  `json:"temp"`
	TempSource string    `json:"tempSource"`
	Power      *float64  `json:"power"`
	Sensor     string    `json:"sensor"`
}

type MemLive struct {
	Total       uint64  `json:"total"`
	Used        uint64  `json:"used"`
	Available   uint64  `json:"available"`
	Cached      uint64  `json:"cached"`
	CommitUsed  uint64  `json:"commitUsed"`
	CommitLimit uint64  `json:"commitLimit"`
	Load        float64 `json:"load"`
}

type GPULive struct {
	ID       string             `json:"id"`
	Usage    float64            `json:"usage"`
	Engines  map[string]float64 `json:"engines"`
	VRAMUsed uint64             `json:"vramUsed"`
	Shared   uint64             `json:"shared"`
	Temp     *float64           `json:"temp"`
	Hotspot  *float64           `json:"hotspot"`
	FanRPM   *float64           `json:"fanRPM"`
	FanPct   *float64           `json:"fanPct"`
	PowerW   *float64           `json:"powerW"`
	PowerPct *float64           `json:"powerPct"`
	PowerMax *float64           `json:"powerMax"`
	CoreMHz  *float64           `json:"coreMHz"`
	MemMHz   *float64           `json:"memMHz"`
	PCIe     string             `json:"pcie"`
}

type DiskLive struct {
	Number int      `json:"number"`
	Read   float64  `json:"read"`
	Write  float64  `json:"write"`
	Active float64  `json:"active"`
	Temp   *float64 `json:"temp"`
	Wear   *float64 `json:"wear"`
}

type NetLive struct {
	Name string  `json:"name"`
	Rx   float64 `json:"rx"`
	Tx   float64 `json:"tx"`
}

type BatteryLive struct {
	Percent   float64 `json:"percent"`
	AC        bool    `json:"ac"`
	Charging  bool    `json:"charging"`
	RateW     float64 `json:"rateW"`
	Voltage   float64 `json:"voltage"`
	Remaining uint64  `json:"remaining"`
	TimeLeft  int64   `json:"timeLeft"`
}

type Live struct {
	T            int64        `json:"t"`
	Uptime       int64        `json:"uptime"`
	Processes    int          `json:"processes"`
	Threads      int          `json:"threads"`
	Handles      int          `json:"handles"`
	CPU          CPULive      `json:"cpu"`
	Memory       MemLive      `json:"memory"`
	GPUs         []GPULive    `json:"gpus"`
	Disks        []DiskLive   `json:"disks"`
	Nets         []NetLive    `json:"nets"`
	Battery      *BatteryLive `json:"battery"`
	Sensors      []Sensor     `json:"sensors"`
	SensorSource string       `json:"sensorSource"`
}

type slowZone struct {
	Name    string  `json:"name"`
	Celsius float64 `json:"celsius"`
}

type slowHardware struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type slowSensor struct {
	Parent string  `json:"parent"`
	Name   string  `json:"name"`
	Type   string  `json:"type"`
	Value  float64 `json:"value"`
}

type slowMonitor struct {
	Source   string             `json:"source"`
	Hardware list[slowHardware] `json:"hardware"`
	Sensors  list[slowSensor]   `json:"sensors"`
}

type slowDisk struct {
	Number       int `json:"number"`
	Temperature  int `json:"temperature"`
	Wear         int `json:"wear"`
	PowerOnHours int `json:"powerOnHours"`
}

type slowBattery struct {
	Charge    int    `json:"charge"`
	Discharge int    `json:"discharge"`
	Voltage   int    `json:"voltage"`
	Remaining uint64 `json:"remaining"`
	Online    bool   `json:"online"`
	Charging  bool   `json:"charging"`
}

type slowSensors struct {
	Zones   list[slowZone] `json:"zones"`
	Monitor *slowMonitor   `json:"monitor"`
	Disks   list[slowDisk] `json:"disks"`
	Battery *slowBattery   `json:"battery"`
}

type Monitor struct {
	mu        sync.Mutex
	inv       Inventory
	slow      slowSensors
	slowDisks map[int]slowDisk
	nvidia    []nvidiaCard
	processor cpuSample
	live      Live
	events    publisher
}

type publisher interface {
	Emit(typ string, data any)
	Count() int
}

func NewMonitor(events publisher) *Monitor {
	return &Monitor{slowDisks: map[int]slowDisk{}, events: events}
}

func (m *Monitor) Inventory() Inventory {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.inv
}

func (m *Monitor) Live() Live {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.live
}

func (m *Monitor) setSlow(s slowSensors) {
	m.mu.Lock()
	defer m.mu.Unlock()
	disks := s.Disks
	if disks == nil {
		disks = m.slow.Disks
	}
	for _, d := range disks {
		m.slowDisks[d.Number] = d
	}
	s.Disks = disks
	m.slow = s
}

func (m *Monitor) setNvidia(g []nvidiaCard) {
	m.mu.Lock()
	m.nvidia = g
	m.mu.Unlock()
}

func (m *Monitor) setProcessor(s cpuSample) {
	m.mu.Lock()
	m.processor = s
	m.mu.Unlock()
}

func (m *Monitor) LoadInventory() {
	native := collectNative()
	raw, err := runInventoryScript()
	inv := buildInventory(raw, native)
	if err != nil {
		inv.Error = err.Error()
	}
	m.mu.Lock()
	m.inv = inv
	m.mu.Unlock()
	m.events.Emit("inventory", inv)
}

func (m *Monitor) Run() {
	go m.LoadInventory()
	go runSlowSensors(m.setSlow)
	go runNvidia(m.setNvidia)
	go runProcessorSensor(m.setProcessor)
	s := newSampler()
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for range t.C {
		live := s.sample(m.Inventory().Networks)
		m.mu.Lock()
		m.enrich(&live)
		m.live = live
		m.mu.Unlock()
		if m.events.Count() > 0 {
			m.events.Emit("live", live)
		}
	}
}

func ptr(v float64) *float64 { return &v }

func round1(v float64) float64 { return math.Round(v*10) / 10 }

var sensorUnits = map[string]string{
	"Temperature": "temp", "Fan": "fan", "Voltage": "voltage", "Power": "power", "Clock": "clock", "Load": "load", "Control": "control",
}

func (m *Monitor) enrich(l *Live) {
	inv := m.inv
	var sensors []Sensor

	for _, z := range m.slow.Zones {
		if z.Celsius > 0 && z.Celsius < 150 {
			sensors = append(sensors, Sensor{Group: "ACPI", Name: zoneName(z.Name), Kind: "temp", Value: z.Celsius, Source: "ACPI"})
		}
	}

	hwName := map[string]slowHardware{}
	if mon := m.slow.Monitor; mon != nil {
		l.SensorSource = mon.Source
		for _, h := range mon.Hardware {
			hwName[h.ID] = h
		}
		for _, s := range mon.Sensors {
			kind, ok := sensorUnits[s.Type]
			if !ok {
				continue
			}
			sensors = append(sensors, Sensor{Group: hwName[s.Parent].Name, Name: s.Name, Kind: kind, Value: round1(s.Value), Source: mon.Source})
		}
	}

	if t, src := cpuTemperature(m.slow, hwName); t != nil {
		l.CPU.Temp, l.CPU.TempSource = t, src
	}
	if mon := m.slow.Monitor; mon != nil {
		for _, s := range mon.Sensors {
			if s.Type == "Power" && strings.EqualFold(hwName[s.Parent].Type, "Cpu") && strings.Contains(strings.ToLower(s.Name), "package") {
				l.CPU.Power = ptr(round1(s.Value))
			}
		}
	}

	l.CPU.Sensor = m.processor.state
	if m.processor.temp != nil {
		l.CPU.Temp, l.CPU.TempSource = m.processor.temp, ryzenSource
		sensors = append(sensors, Sensor{Group: inv.CPU.Name, Name: "Temperatura", Kind: "temp", Value: *m.processor.temp, Source: "CPU"})
	}
	if m.processor.power != nil {
		l.CPU.Power = m.processor.power
		sensors = append(sensors, Sensor{Group: inv.CPU.Name, Name: "Energia", Kind: "power", Value: *m.processor.power, Source: "CPU"})
	}

	for i := range l.GPUs {
		g := &l.GPUs[i]
		name := ""
		for _, ig := range inv.GPUs {
			if ig.ID == g.ID {
				name = ig.Name
			}
		}
		for _, nv := range m.nvidia {
			if !sameCard(name, nv.Name) {
				continue
			}
			if nv.Temp != nil {
				g.Temp = nv.Temp
			}
			if nv.CoreMHz != nil {
				g.CoreMHz = nv.CoreMHz
			}
			if nv.MemMHz != nil {
				g.MemMHz = nv.MemMHz
			}
			g.PowerW, g.PowerMax, g.FanPct, g.PCIe = nv.PowerW, nv.PowerMax, nv.FanPct, nv.PCIe
			g.Hotspot = nv.Hotspot
			if nv.MemUsed != nil {
				g.VRAMUsed = uint64(*nv.MemUsed)
			}
			if nv.Usage != nil && *nv.Usage > g.Usage {
				g.Usage = *nv.Usage
			}
		}
		if g.Temp == nil && m.slow.Monitor != nil {
			for _, s := range m.slow.Monitor.Sensors {
				h := hwName[s.Parent]
				if s.Type == "Temperature" && strings.HasPrefix(strings.ToLower(h.Type), "gpu") && normalizeName(h.Name) == normalizeName(name) && strings.Contains(s.Name, "Core") {
					g.Temp = ptr(round1(s.Value))
				}
			}
		}
		if g.Temp != nil {
			sensors = append(sensors, Sensor{Group: name, Name: "Temperatura", Kind: "temp", Value: *g.Temp, Source: "GPU"})
		}
		if g.Hotspot != nil {
			sensors = append(sensors, Sensor{Group: name, Name: "Hotspot", Kind: "temp", Value: *g.Hotspot, Source: "GPU"})
		}
		if g.FanRPM != nil && *g.FanRPM > 0 {
			sensors = append(sensors, Sensor{Group: name, Name: "Ventoinha", Kind: "fan", Value: *g.FanRPM, Source: "GPU"})
		}
	}

	for i := range l.Disks {
		d := &l.Disks[i]
		if sd, ok := m.slowDisks[d.Number]; ok {
			if sd.Temperature > 0 {
				d.Temp = ptr(float64(sd.Temperature))
			}
			if sd.Wear > 0 {
				d.Wear = ptr(float64(sd.Wear))
			}
		}
		if d.Temp != nil {
			name := ""
			for _, id := range inv.Disks {
				if id.Number == d.Number {
					name = id.Model
				}
			}
			sensors = append(sensors, Sensor{Group: name, Name: "Temperatura", Kind: "temp", Value: *d.Temp, Source: "SMART"})
		}
	}

	if b := m.slow.Battery; b != nil && l.Battery != nil {
		rate := b.Discharge
		if b.Charge > 0 {
			rate = b.Charge
		}
		l.Battery.RateW = round1(float64(rate) / 1000)
		l.Battery.Voltage = round1(float64(b.Voltage) / 1000)
		l.Battery.Remaining = b.Remaining
		l.Battery.Charging = b.Charging || l.Battery.Charging
	}

	sort.SliceStable(sensors, func(i, j int) bool { return sensors[i].Group < sensors[j].Group })
	if sensors == nil {
		sensors = []Sensor{}
	}
	l.Sensors = sensors
}

func zoneName(n string) string {
	parts := strings.Split(n, `\`)
	last := parts[len(parts)-1]
	last = strings.TrimSuffix(last, "_0")
	if last == "" {
		return "Zona térmica"
	}
	return "Zona " + last
}

var cpuTempNames = []string{"cpu package", "core (tctl/tdie)", "tctl/tdie", "package", "tdie", "tctl", "core max", "core average", "cpu"}

func cpuTemperature(s slowSensors, hw map[string]slowHardware) (*float64, string) {
	if s.Monitor != nil {
		var temps []slowSensor
		for _, x := range s.Monitor.Sensors {
			if x.Type == "Temperature" && strings.EqualFold(hw[x.Parent].Type, "Cpu") && x.Value > 0 {
				temps = append(temps, x)
			}
		}
		for _, want := range cpuTempNames {
			for _, x := range temps {
				if strings.Contains(strings.ToLower(x.Name), want) {
					return ptr(round1(x.Value)), s.Monitor.Source
				}
			}
		}
		if len(temps) > 0 {
			return ptr(round1(temps[0].Value)), s.Monitor.Source
		}
	}
	return nil, ""
}

func diagonalInches(wcm, hcm int) float64 {
	return math.Round(math.Hypot(float64(wcm), float64(hcm))/2.54*10) / 10
}
