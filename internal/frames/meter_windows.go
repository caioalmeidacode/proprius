//go:build windows

package frames

import (
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"proprius/internal/win32"
)

const (
	sessionName = "Proprius Frames"

	traceRealTime      = 0x00000100
	processRealTime    = 0x00000100
	processEventRecord = 0x10000000
	wnodeTracedGUID    = 0x00020000
	clockQPC           = 1
	controlStop        = 1
	providerEnable     = 1
	levelInformation   = 4
	filterTypeEventID  = 0x80000200
	parametersVersion2 = 2
	invalidTrace       = ^uintptr(0)
	presentTest        = 1
	dxgiPresent        = 42
	dxgiPresentOverlay = 55
	d3d9Present        = 1
	kernelPresent      = 184
	kernelFlip         = 168
	kernelFlipOverlay  = 252
	kernelHistory      = 171
	keywordEvents      = 0x2
	keywordKernel      = 0x8000000
	header32Bit        = 0x20
	stopTimeout        = 3 * time.Second
)

type guid struct {
	a    uint32
	b, c uint16
	d    [8]byte
}

var (
	providerDXGI   = guid{0xCA11C036, 0x0102, 0x4A2D, [8]byte{0xA6, 0xAD, 0xF0, 0x3C, 0xFE, 0xD5, 0xD3, 0xC9}}
	providerD3D9   = guid{0x783ACA0A, 0x790E, 0x4D7F, [8]byte{0x84, 0x51, 0xAA, 0x85, 0x05, 0x11, 0xC6, 0xB9}}
	providerKernel = guid{0x802EC45A, 0x1E99, 0x4B83, [8]byte{0x99, 0x20, 0x87, 0xC9, 0x82, 0x77, 0xBA, 0x9D}}
)

type traceProperties struct {
	bufferSize        uint32
	providerID        uint32
	historicalContext uint64
	timeStamp         int64
	id                guid
	clientContext     uint32
	flags             uint32
	bufferKB          uint32
	minimumBuffers    uint32
	maximumBuffers    uint32
	maximumFileSize   uint32
	logFileMode       uint32
	flushTimer        uint32
	enableFlags       uint32
	ageLimit          int32
	numberOfBuffers   uint32
	freeBuffers       uint32
	eventsLost        uint32
	buffersWritten    uint32
	logBuffersLost    uint32
	realTimeLost      uint32
	loggerThread      uintptr
	logFileNameOffset uint32
	loggerNameOffset  uint32
	name              [128]uint16
}

type eventIDFilter struct {
	in       uint8
	reserved uint8
	count    uint16
	ids      [4]uint16
}

type filterDescriptor struct {
	ptr  unsafe.Pointer
	size uint32
	typ  uint32
}

type enableParameters struct {
	version       uint32
	property      uint32
	control       uint32
	source        guid
	filter        *filterDescriptor
	filterCount   uint32
	filterPadding uint32
}

type eventRecord struct {
	size            uint16
	headerType      uint16
	flags           uint16
	property        uint16
	threadID        uint32
	processID       uint32
	timeStamp       int64
	provider        guid
	id              uint16
	version         uint8
	channel         uint8
	level           uint8
	opcode          uint8
	task            uint16
	keyword         uint64
	processorTime   uint64
	activity        guid
	bufferContext   uint32
	extendedCount   uint16
	userDataLength  uint16
	extendedData    unsafe.Pointer
	userData        unsafe.Pointer
	userContextData unsafe.Pointer
}

type traceLogFile struct {
	logFileName    *uint16
	loggerName     *uint16
	currentTime    int64
	buffersRead    uint32
	processMode    uint32
	currentEvent   [88]byte
	header         [280]byte
	bufferCallback uintptr
	bufferSize     uint32
	filled         uint32
	eventsLost     uint32
	recordCallback uintptr
	isKernelTrace  uint32
	context        uintptr
}

type Meter struct {
	session uint64
	trace   uintptr
	tracker *tracker
	done    chan struct{}
	stop    sync.Once
}

var (
	current        *tracker
	currentMu      sync.RWMutex
	recordCallback = syscall.NewCallback(onEvent)
)

func onEvent(e *eventRecord) uintptr {
	currentMu.RLock()
	t := current
	currentMu.RUnlock()
	if t == nil {
		return 0
	}
	s := stream{pid: e.processID, source: sourceDXGI}
	switch {
	case e.provider == providerDXGI && (e.id == dxgiPresent || e.id == dxgiPresentOverlay):
		if e.userData == nil {
			return 0
		}
		chain, flags := presentFields(unsafe.Slice((*byte)(e.userData), e.userDataLength), e.flags&header32Bit != 0)
		if flags&presentTest != 0 {
			return 0
		}
		s.chain = chain
	case e.provider == providerD3D9 && e.id == d3d9Present:
		s.source = sourceD3D9
	case e.provider == providerKernel && e.id == kernelPresent:
		s.source = sourceKernel
	case e.provider == providerKernel && (e.id == kernelFlip || e.id == kernelFlipOverlay):
		t.present(e.processID, true)
		return 0
	case e.provider == providerKernel && e.id == kernelHistory:
		t.present(e.processID, false)
		return 0
	default:
		return 0
	}
	t.add(s, e.timeStamp)
	return 0
}

func presentFields(data []byte, narrow bool) (chain uint64, flags uint32) {
	switch {
	case narrow && len(data) >= 8:
		return uint64(win32.Le32(data, 0)), win32.Le32(data, 4)
	case !narrow && len(data) >= 12:
		return win32.Le64(data, 0), win32.Le32(data, 8)
	}
	return 0, 0
}

func newProperties() *traceProperties {
	p := &traceProperties{
		flags: wnodeTracedGUID, clientContext: clockQPC, logFileMode: traceRealTime,
		bufferKB: 64, minimumBuffers: 16, maximumBuffers: 128, flushTimer: 1,
	}
	p.bufferSize = uint32(unsafe.Sizeof(*p))
	p.loggerNameOffset = uint32(unsafe.Offsetof(p.name))
	return p
}

func stopSession() {
	win32.ProcControlTraceW.Call(0, win32.PtrOf(win32.Utf16Ptr(sessionName)), win32.PtrOf(newProperties()), controlStop)
}

func enable(session uint64, provider *guid, keyword uint64, ids ...uint16) error {
	filter := &eventIDFilter{in: 1, count: uint16(len(ids))}
	copy(filter.ids[:], ids)
	desc := &filterDescriptor{ptr: unsafe.Pointer(filter), size: uint32(4 + 2*len(ids)), typ: filterTypeEventID}
	params := &enableParameters{version: parametersVersion2, filter: desc, filterCount: 1}
	r, _, _ := win32.ProcEnableTraceEx2.Call(uintptr(session), win32.PtrOf(provider), providerEnable, levelInformation, uintptr(keyword), 0, 0, win32.PtrOf(params))
	runtime.KeepAlive(filter)
	runtime.KeepAlive(desc)
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}

func Start() (*Meter, error) {
	stopSession()
	m := &Meter{tracker: newTracker(), done: make(chan struct{})}
	if r, _, _ := win32.ProcStartTraceW.Call(win32.PtrOf(&m.session), win32.PtrOf(win32.Utf16Ptr(sessionName)), win32.PtrOf(newProperties())); r != 0 {
		return nil, fmt.Errorf("Windows refused the measurement (%w)", syscall.Errno(r))
	}
	enabled := 0
	var failed error
	for _, p := range []struct {
		id      *guid
		keyword uint64
		events  []uint16
	}{
		{&providerDXGI, keywordEvents, []uint16{dxgiPresent, dxgiPresentOverlay}},
		{&providerD3D9, keywordEvents, []uint16{d3d9Present}},
		{&providerKernel, keywordKernel, []uint16{kernelPresent, kernelFlip, kernelFlipOverlay, kernelHistory}},
	} {
		if err := enable(m.session, p.id, p.keyword, p.events...); err != nil {
			failed = err
		} else {
			enabled++
		}
	}
	if enabled == 0 {
		stopSession()
		return nil, fmt.Errorf("Windows refused the measurement (%w)", failed)
	}

	currentMu.Lock()
	current = m.tracker
	currentMu.Unlock()
	log := &traceLogFile{loggerName: win32.Utf16Ptr(sessionName), processMode: processRealTime | processEventRecord, recordCallback: recordCallback}
	trace, _, err := win32.ProcOpenTraceW.Call(win32.PtrOf(log))
	if trace == invalidTrace {
		stopSession()
		return nil, fmt.Errorf("Windows refused the measurement (%w)", err)
	}
	m.trace = trace
	go func() {
		defer close(m.done)
		win32.ProcProcessTrace.Call(win32.PtrOf(&m.trace), 1, 0, 0)
		runtime.KeepAlive(log)
	}()
	return m, nil
}

func (m *Meter) Stats(pid uint32) (Stats, bool) { return m.tracker.stats(pid) }

func (m *Meter) Stop() {
	m.stop.Do(func() {
		stopSession()
		win32.ProcCloseTrace.Call(m.trace)
		select {
		case <-m.done:
		case <-time.After(stopTimeout):
		}
		currentMu.Lock()
		if current == m.tracker {
			current = nil
		}
		currentMu.Unlock()
	})
}
