//go:build windows

package hardware

import (
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"proprius/internal/win32"
)

const (
	pdhFmtDouble = 0x00000200
	pdhFmtNoCap  = 0x00008000
	pdhMoreData  = 0x800007D2
	pdhItemSize  = 24
)

type pdhQuery struct {
	handle   uintptr
	counters map[string]uintptr
}

func newPdhQuery(paths map[string][]string) *pdhQuery {
	q := &pdhQuery{counters: map[string]uintptr{}}
	if r, _, _ := win32.ProcPdhOpenQueryW.Call(0, 0, win32.PtrOf(&q.handle)); r != 0 {
		return q
	}
	for key, candidates := range paths {
		for _, p := range candidates {
			var c uintptr
			if r, _, _ := win32.ProcPdhAddEnglishCounterW.Call(q.handle, win32.PtrOf(win32.Utf16Ptr(p)), 0, win32.PtrOf(&c)); r == 0 {
				q.counters[key] = c
				break
			}
		}
	}
	win32.ProcPdhCollectQueryData.Call(q.handle)
	return q
}

func (q *pdhQuery) collect() {
	if q.handle != 0 {
		win32.ProcPdhCollectQueryData.Call(q.handle)
	}
}

func (q *pdhQuery) values(key string) map[string]float64 {
	out := map[string]float64{}
	c, ok := q.counters[key]
	if !ok {
		return out
	}
	var size, count uint32
	r, _, _ := win32.ProcPdhGetFormattedCounterArrayW.Call(c, pdhFmtDouble|pdhFmtNoCap, win32.PtrOf(&size), win32.PtrOf(&count), 0)
	if uint32(r) != pdhMoreData || size == 0 {
		return out
	}
	buf := make([]byte, size)
	r, _, _ = win32.ProcPdhGetFormattedCounterArrayW.Call(c, pdhFmtDouble|pdhFmtNoCap, win32.PtrOf(&size), win32.PtrOf(&count), uintptr(unsafe.Pointer(&buf[0])))
	if r != 0 {
		return out
	}
	for i := 0; i < int(count); i++ {
		item := buf[i*pdhItemSize:]
		if win32.Le32(item, 8) > 1 {
			continue
		}
		name := syscall.UTF16ToString(unsafe.Slice(*(**uint16)(unsafe.Pointer(&item[0])), 512))
		out[name] = *(*float64)(unsafe.Pointer(&item[16]))
	}
	return out
}

type memStatus struct {
	load                    uint32
	total, avail            uint64
	commitLimit, commitFree uint64
}

func memoryStatus() memStatus {
	var m struct {
		length, load                                  uint32
		total, avail, pageTotal, pageAvail, virtTotal uint64
		virtAvail, extended                           uint64
	}
	m.length = uint32(unsafe.Sizeof(m))
	win32.ProcGlobalMemoryStatusEx.Call(win32.PtrOf(&m))
	return memStatus{load: m.load, total: m.total, avail: m.avail, commitLimit: m.pageTotal, commitFree: m.pageAvail}
}

type perfInfo struct {
	cb                                       uint32
	commitTotal, commitLimit, commitPeak     uintptr
	physTotal, physAvail, systemCache        uintptr
	kernelTotal, kernelPaged, kernelNonpaged uintptr
	pageSize                                 uintptr
	handles, processes, threads              uint32
}

type sampler struct {
	q *pdhQuery
}

func newSampler() *sampler {
	return &sampler{q: newPdhQuery(map[string][]string{
		"cpu":    {`\Processor Information(*)\% Processor Utility`, `\Processor Information(*)\% Processor Time`},
		"perf":   {`\Processor Information(_Total)\% Processor Performance`},
		"freq":   {`\Processor Information(_Total)\Processor Frequency`},
		"gpu":    {`\GPU Engine(*)\Utilization Percentage`},
		"vram":   {`\GPU Adapter Memory(*)\Dedicated Usage`},
		"shared": {`\GPU Adapter Memory(*)\Shared Usage`},
		"dread":  {`\PhysicalDisk(*)\Disk Read Bytes/sec`},
		"dwrite": {`\PhysicalDisk(*)\Disk Write Bytes/sec`},
		"didle":  {`\PhysicalDisk(*)\% Idle Time`},
		"nrx":    {`\Network Interface(*)\Bytes Received/sec`},
		"ntx":    {`\Network Interface(*)\Bytes Sent/sec`},
	})}
}

func (s *sampler) sample(nets []NetInfo) Live {
	s.q.collect()
	l := Live{T: time.Now().Unix(), GPUs: []GPULive{}, Disks: []DiskLive{}, Nets: []NetLive{}}
	up, _, _ := win32.ProcGetTickCount64.Call()
	l.Uptime = int64(up / 1000)

	type core struct {
		g, c int
		v    float64
	}
	var cores []core
	for name, v := range s.q.values("cpu") {
		v = min(max(v, 0), 100)
		if name == "_Total" {
			l.CPU.Usage = v
		} else if g, c, ok := coreIndex(name); ok {
			cores = append(cores, core{g, c, v})
		}
	}
	sort.Slice(cores, func(i, j int) bool {
		if cores[i].g != cores[j].g {
			return cores[i].g < cores[j].g
		}
		return cores[i].c < cores[j].c
	})
	l.CPU.Cores = make([]float64, len(cores))
	for i, c := range cores {
		l.CPU.Cores[i] = round1(c.v)
	}
	l.CPU.Usage = round1(l.CPU.Usage)
	for _, perf := range s.q.values("perf") {
		for _, f := range s.q.values("freq") {
			l.CPU.MHz = float64(int(f * perf / 100))
		}
	}

	m := memoryStatus()
	l.Memory = MemLive{Total: m.total, Available: m.avail, Used: m.total - m.avail, CommitLimit: m.commitLimit, CommitUsed: m.commitLimit - m.commitFree, Load: float64(m.load)}
	var pi perfInfo
	pi.cb = uint32(unsafe.Sizeof(pi))
	if r, _, _ := win32.ProcK32GetPerformanceInfo.Call(win32.PtrOf(&pi), uintptr(pi.cb)); r != 0 {
		l.Memory.Cached = uint64(pi.systemCache) * uint64(pi.pageSize)
		l.Processes, l.Threads, l.Handles = int(pi.processes), int(pi.threads), int(pi.handles)
	}

	engines := map[string]map[string]float64{}
	for name, v := range s.q.values("gpu") {
		luid := luidOf(name)
		_, eng, ok := strings.Cut(name, "engtype_")
		if luid == "" || !ok {
			continue
		}
		if engines[luid] == nil {
			engines[luid] = map[string]float64{}
		}
		engines[luid][eng] += v
	}
	vram, shared := map[string]float64{}, map[string]float64{}
	for name, v := range s.q.values("vram") {
		vram[luidOf(name)] += v
	}
	for name, v := range s.q.values("shared") {
		shared[luidOf(name)] += v
	}
	for _, a := range adapters() {
		g := GPULive{ID: a.luid, Engines: map[string]float64{}}
		for eng, v := range engines[a.luid] {
			v = round1(min(v, 100))
			g.Engines[eng] = v
			if v > g.Usage {
				g.Usage = v
			}
		}
		g.VRAMUsed, g.Shared = uint64(vram[a.luid]), uint64(shared[a.luid])
		p := adapterPerf(a.handle)
		if p.temp > 0 && p.temp < 200 {
			g.Temp = ptr(round1(p.temp))
		}
		if p.fan > 0 {
			g.FanRPM = ptr(p.fan)
		}
		if p.power > 0 {
			g.PowerPct = ptr(round1(p.power))
		}
		if p.coreMHz > 0 {
			g.CoreMHz = ptr(float64(int(p.coreMHz)))
		}
		if p.memMHz > 0 {
			g.MemMHz = ptr(float64(int(p.memMHz)))
		}
		l.GPUs = append(l.GPUs, g)
	}

	reads, writes, idle := s.q.values("dread"), s.q.values("dwrite"), s.q.values("didle")
	for name, r := range reads {
		num, _, _ := strings.Cut(name, " ")
		n, err := strconv.Atoi(num)
		if err != nil {
			continue
		}
		l.Disks = append(l.Disks, DiskLive{Number: n, Read: r, Write: writes[name], Active: round1(min(max(100-idle[name], 0), 100))})
	}
	sort.Slice(l.Disks, func(i, j int) bool { return l.Disks[i].Number < l.Disks[j].Number })

	tx := s.q.values("ntx")
	for name, rx := range s.q.values("nrx") {
		label := ""
		for _, n := range nets {
			if pdhNetName(n.Description) == strings.ToLower(name) {
				label = n.Name
			}
		}
		if label != "" {
			l.Nets = append(l.Nets, NetLive{Name: label, Rx: rx, Tx: tx[name]})
		}
	}

	var ps struct {
		ac, flag, percent, status byte
		life, full                uint32
	}
	if r, _, _ := win32.ProcGetSystemPowerStatus.Call(win32.PtrOf(&ps)); r != 0 && ps.flag != 128 && ps.flag != 255 && ps.percent != 255 {
		b := &BatteryLive{Percent: float64(ps.percent), AC: ps.ac == 1, Charging: ps.flag&8 != 0, TimeLeft: -1}
		if ps.life != 0xFFFFFFFF {
			b.TimeLeft = int64(ps.life)
		}
		l.Battery = b
	}
	return l
}
