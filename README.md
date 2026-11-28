# Proprius

Hardware viewer for Windows: processor, graphics, memory, motherboard, storage, network, displays, battery, audio and sensors in one window, with live usage, clocks and temperatures.

## Sources

| Part | Static data | Live data |
| --- | --- | --- |
| Processor | CPUID (assembly), `GetLogicalProcessorInformationEx`, `Win32_Processor` | `% Processor Utility` and `% Processor Performance` counters |
| Graphics | D3DKMT adapter info, `Win32_VideoController` | `GPU Engine` and `GPU Adapter Memory` counters, D3DKMT adapter and node perf data, `nvidia-smi` |
| Memory | `Win32_PhysicalMemory`, `Win32_PhysicalMemoryArray` | `GlobalMemoryStatusEx`, `GetPerformanceInfo` |
| Motherboard | `Win32_BaseBoard`, `Win32_BIOS`, `Win32_Tpm`, Secure Boot | — |
| Storage | `MSFT_PhysicalDisk`, `MSFT_StorageReliabilityCounter`, partitions and volumes | `PhysicalDisk` counters, reliability counters |
| Network | `MSFT_NetAdapter`, IP addresses and routes | `Network Interface` counters |
| Displays | `WmiMonitorID`, `WmiMonitorBasicDisplayParams`, `EnumDisplaySettings` | — |
| Battery | `Win32_Battery`, `BatteryStaticData`, `BatteryFullChargedCapacity`, `BatteryCycleCount` | `GetSystemPowerStatus`, `BatteryStatus` |
| Sensors | — | ACPI thermal zones, LibreHardwareMonitor or OpenHardwareMonitor WMI when running |

CPU core temperature needs a kernel driver that Windows does not ship. Proprius reads it from LibreHardwareMonitor when that app is open and falls back to ACPI thermal zones.

## Requirements

| | |
| --- | --- |
| Build | Go 1.24+ (standard library only), amd64 |
| Run | Windows 10 2004+ or 11, administrator rights, Microsoft Edge (Chrome or Brave as fallback) |

## Build

```
build.bat
```

```
sh build.sh
```

Output: `dist/Proprius.exe`. Windows resources (icon, version info, manifest with `requireAdministrator` and per-monitor DPI awareness) live in `rsrc_windows_amd64.syso`; regenerate with:

```
go run tools/winres/main.go
```

## Data

`%LOCALAPPDATA%\Proprius`

| Path | Content |
| --- | --- |
| `session.json` | Port and token of the running instance |
| `webview/` | Interface browser profile |

## Layout

| Path | Purpose |
| --- | --- |
| `main.go`, `api.go`, `events.go` | Local HTTP server, API and event stream |
| `cpu.go`, `cpuid_*.go`, `cpuid_amd64.s` | CPUID decoding |
| `inventory.go` | Inventory model and merge of native and CIM data |
| `monitor.go`, `helpers.go` | Live sampling, sensor selection and parsers |
| `scripts/` | Embedded PowerShell for CIM inventory and slow sensors |
| `*_windows.go` | PDH, D3DKMT, topology, displays, helpers and window |
| `platform_other.go` | Stubs for tests on other systems |
| `web/` | Embedded interface |
| `assets/` | Icon sources |
| `tools/winres/` | Windows resource generator |

## License

Fonts: Geist, SIL Open Font License (`web/fonts/LICENSE.txt`).
