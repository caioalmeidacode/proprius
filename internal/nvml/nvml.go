package nvml

type Reading struct {
	Name     string
	Temp     *float64
	Usage    *float64
	CoreMHz  *float64
	MemMHz   *float64
	PowerW   *float64
	PowerMax *float64
	FanPct   *float64
	MemUsed  *float64
	PCIe     string
}
