package overlay

import (
	"fmt"
	"strings"

	"proprius/internal/frames"
	"proprius/internal/hardware"
)

type Row struct {
	Label string
	Value string
}

type Block struct {
	Name string
	Lead string
	Fill float64
	Rows []Row
}

type Game struct {
	FPS    string
	MS     string
	Marks  []Row
	Recent []float64
}

type Panel struct {
	Game   *Game
	Blocks []Block
}

var nameNoise = []string{
	"(R)", "(r)", "(TM)", "(tm)", "®", "™",
	"NVIDIA", "GeForce", "Advanced Micro Devices, Inc.", "AMD", "Intel",
	"with Radeon Graphics", "Processor", "CPU", "Laptop GPU",
}

func shortName(name, fallback string) string {
	s, _, _ := strings.Cut(name, "@")
	for _, n := range nameNoise {
		s = strings.ReplaceAll(s, n, " ")
	}
	var words []string
	for _, w := range strings.Fields(s) {
		if !strings.HasSuffix(w, "-Core") {
			words = append(words, w)
		}
	}
	if len(words) == 0 {
		return fallback
	}
	return strings.Join(words, " ")
}

func decimal(v float64, digits int) string {
	return strings.Replace(fmt.Sprintf("%.*f", digits, v), ".", ",", 1)
}

func percent(v float64) string { return decimal(v, 0) + "%" }

func gigabytes(used, total uint64) string {
	const gb = 1 << 30
	return decimal(float64(used)/gb, 1) + " / " + decimal(float64(total)/gb, 0) + " GB"
}

func mainGPU(inv hardware.Inventory, live hardware.Live) (hardware.GPUInfo, hardware.GPULive, bool) {
	var info hardware.GPUInfo
	var now hardware.GPULive
	found := false
	for _, g := range inv.GPUs {
		for _, l := range live.GPUs {
			if l.ID != g.ID {
				continue
			}
			if !found || (info.Integrated && !g.Integrated) {
				info, now, found = g, l, true
			}
		}
	}
	return info, now, found
}

func gpuBlock(inv hardware.Inventory, live hardware.Live) (Block, bool) {
	g, l, ok := mainGPU(inv, live)
	if !ok {
		return Block{}, false
	}
	b := Block{Name: shortName(g.Name, "Placa de vídeo"), Lead: percent(l.Usage), Fill: l.Usage / 100}
	if l.Temp != nil {
		b.Rows = append(b.Rows, Row{"Temperatura", decimal(*l.Temp, 0) + " °C"})
	}
	if l.Hotspot != nil {
		b.Rows = append(b.Rows, Row{"Hotspot", decimal(*l.Hotspot, 0) + " °C"})
	}
	if l.CoreMHz != nil {
		b.Rows = append(b.Rows, Row{"Clock", decimal(*l.CoreMHz, 0) + " MHz"})
	}
	if l.MemMHz != nil {
		b.Rows = append(b.Rows, Row{"Clock da VRAM", decimal(*l.MemMHz, 0) + " MHz"})
	}
	if g.VRAM > 0 {
		b.Rows = append(b.Rows, Row{"VRAM", gigabytes(l.VRAMUsed, g.VRAM)})
	}
	if l.PowerW != nil {
		b.Rows = append(b.Rows, Row{"Energia", decimal(*l.PowerW, 0) + " W"})
	}
	return b, true
}

func cpuBlock(inv hardware.Inventory, live hardware.Live) Block {
	b := Block{Name: shortName(inv.CPU.Name, "Processador"), Lead: percent(live.CPU.Usage), Fill: live.CPU.Usage / 100}
	if live.CPU.Temp != nil {
		b.Rows = append(b.Rows, Row{"Temperatura", decimal(*live.CPU.Temp, 0) + " °C"})
	}
	if live.CPU.MHz > 0 {
		b.Rows = append(b.Rows, Row{"Clock", decimal(live.CPU.MHz, 0) + " MHz"})
	}
	if live.CPU.Power != nil {
		b.Rows = append(b.Rows, Row{"Energia", decimal(*live.CPU.Power, 0) + " W"})
	}
	return b
}

func memoryBlock(live hardware.Live) Block {
	m := live.Memory
	return Block{Name: "Memória RAM", Lead: percent(m.Load), Fill: m.Load / 100, Rows: []Row{{"Em uso", gigabytes(m.Used, m.Total)}}}
}

func gameOf(s frames.Stats) *Game {
	return &Game{
		FPS: decimal(s.FPS, 0),
		MS:  decimal(s.MS, 1) + " ms",
		Marks: []Row{
			{"1% low", decimal(s.Low1, 0)},
			{"Mín.", decimal(s.Min, 0)},
			{"Média", decimal(s.Avg, 0)},
			{"Máx.", decimal(s.Max, 0)},
		},
		Recent: s.Recent,
	}
}

func Build(inv hardware.Inventory, live hardware.Live, stats *frames.Stats) Panel {
	var p Panel
	if stats != nil {
		p.Game = gameOf(*stats)
	}
	if live.T == 0 {
		return p
	}
	if b, ok := gpuBlock(inv, live); ok {
		p.Blocks = append(p.Blocks, b)
	}
	p.Blocks = append(p.Blocks, cpuBlock(inv, live), memoryBlock(live))
	return p
}
