package overlay

import (
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"proprius/internal/frames"
	"proprius/internal/hardware"
)

func ptr(v float64) *float64 { return &v }

func sample() (hardware.Inventory, hardware.Live, *frames.Stats) {
	var inv hardware.Inventory
	inv.CPU.Name = "AMD Ryzen 5 5600G with Radeon Graphics"
	inv.GPUs = []hardware.GPUInfo{
		{ID: "i", Name: "AMD Radeon(TM) Graphics", Integrated: true},
		{ID: "d", Name: "NVIDIA GeForce RTX 2060", VRAM: 6 << 30},
	}
	live := hardware.Live{T: 1}
	live.CPU = hardware.CPULive{Usage: 84, MHz: 4450, Temp: ptr(68), TempSource: "LibreHardwareMonitor"}
	live.Memory = hardware.MemLive{Total: 32 << 30, Used: 13500 << 20, Load: 41}
	live.GPUs = []hardware.GPULive{
		{ID: "i", Usage: 2},
		{ID: "d", Usage: 98, Temp: ptr(74), Hotspot: ptr(88.4), CoreMHz: ptr(1845), MemMHz: ptr(7001), PowerW: ptr(170.6), VRAMUsed: 5882 << 20},
	}
	st := &frames.Stats{FPS: 64, MS: 15.6, Low1: 50, Min: 54, Avg: 61, Max: 68}
	for i := 0; i < 120; i++ {
		st.Recent = append(st.Recent, 16+1.6*math.Sin(float64(i)*1.7)*math.Sin(float64(i)*0.31))
	}
	st.Recent[70] = 27
	return inv, live, st
}

func TestBuildUsesDedicatedCardAndShortNames(t *testing.T) {
	inv, live, st := sample()
	p := Build(inv, live, st)
	if len(p.Blocks) != 3 || p.Blocks[0].Name != "RTX 2060" || p.Blocks[1].Name != "Ryzen 5 5600G" {
		t.Fatalf("%+v", p.Blocks)
	}
	if p.Blocks[0].Lead != "98%" || p.Blocks[0].Rows[0] != (Row{"Temperature", "74 °C"}) || p.Blocks[0].Rows[1] != (Row{"Hotspot", "88 °C"}) || p.Blocks[0].Rows[4].Value != "5.7 / 6 GB" {
		t.Fatalf("%+v", p.Blocks[0])
	}
	if p.Game == nil || p.Game.FPS != "64" || p.Game.MS != "15.6 ms" {
		t.Fatalf("%+v", p.Game)
	}
}

func TestBuildHidesMissingTemperatureAndGame(t *testing.T) {
	inv, live, _ := sample()
	live.CPU.Temp = nil
	p := Build(inv, live, nil)
	if p.Game != nil || p.Blocks[1].Rows[0].Label != "Clock" {
		t.Fatalf("%+v", p)
	}
}

func TestShortName(t *testing.T) {
	for in, want := range map[string]string{
		"AMD Ryzen 7 7800X3D 8-Core Processor":      "Ryzen 7 7800X3D",
		"Intel(R) Core(TM) i5-11400H CPU @ 2.70GHz": "Core i5-11400H",
		"NVIDIA GeForce GTX 1660":                   "GTX 1660",
		"AMD Radeon RX 6600":                        "Radeon RX 6600",
		"AMD Radeon(TM) Graphics":                   "Radeon Graphics",
		"":                                          "fallback",
	} {
		if got := shortName(in, "fallback"); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func TestDrawEveryScale(t *testing.T) {
	inv, live, st := sample()
	p := Build(inv, live, st)
	for _, height := range []int{720, 1080, 1440, 1600, 2160} {
		a, err := loadAtlas(height)
		if err != nil {
			t.Fatal(err)
		}
		if edge := Draw(a, p, false).RGBAAt(0, 0).A; edge < solid.A {
			t.Fatalf("%d: plain background too light: %d", height, edge)
		}
		img := Draw(a, p, true)
		if img.Rect.Dx() != a.px(panelWidth) || img.RGBAAt(0, 0).A < glass.A || img.RGBAAt(img.Rect.Dx()/2, 3).A < glass.A {
			t.Fatalf("%d: %v", height, img.Rect)
		}
		for i := 0; i < len(img.Pix); i += 4 {
			if v := img.Pix[i : i+4]; v[0] > v[3] || v[1] > v[3] || v[2] > v[3] {
				t.Fatalf("%d: pixel %d is not premultiplied: %v", height, i/4, v)
			}
		}
		if dir := os.Getenv("OVERLAY_OUT"); dir != "" {
			f, _ := os.Create(filepath.Join(dir, p.Blocks[0].Name+"-"+atlasName(a)+".png"))
			png.Encode(f, img)
			f.Close()
		}
	}
}

func atlasName(a *atlas) string {
	for _, s := range atlasScales {
		if s.scale == a.scale {
			return s.name
		}
	}
	return ""
}
