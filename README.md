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

Graphics lists render adapters only: software adapters such as the Microsoft Basic Render Driver and indirect display adapters are skipped.

## Computer name

*Renomear* on the overview sets the machine name with `SetComputerNameExW(ComputerNamePhysicalDnsHostname)`: up to 15 letters, digits or hyphens, not only digits, no hyphen at either end. Windows applies it at the next restart; until then the overview shows the pending name (`ComputerName` against `ActiveComputerName` in the registry) and offers *Reiniciar agora* (`shutdown /r /t 5`).

## Fan control

The page of an NVIDIA graphics card has *Controle da ventoinha*: Proprius takes over the card fans and keeps them on a curve with a floor, so they never stop while the card heats up. It replaces the card's zero-RPM mode, which on some cards fails to spin the fans up again.

| Step | Effect |
| --- | --- |
| *Ativar* | Saves `enabled` in `fan.json`, starts `Proprius.exe -fan` and registers the `Proprius` scheduled task: at logon, highest privileges, no time limit |
| `-fan` | Runs without a window, one instance per session. Every 2 seconds reads the GPU temperature through NVML and sets every fan to the curve value, within the card's minimum and maximum |
| *Desativar* | Saves `enabled: false` and deletes the task; the running instance hands the fans back to the card's automatic control and exits |

The choice lives in `%LOCALAPPDATA%\Proprius`, so each computer keeps its own. Opening Proprius with the control on renews the task (the executable may have moved) and starts `-fan` if it is not running.

Two curves, edited in `fan.json` as `{"temp": °C, "pct": %}` points with rising temperature and speed. *Modo* picks one: `curve` for *Normal*, `gaming` for *Gaming*.

| GPU | Normal | Gaming |
| --- | --- | --- |
| up to 45 °C | 35% | 55% |
| 50 °C | 35% | 62.5% |
| 55 °C | 40% | 70% |
| 60 °C | 45% | 77.5% |
| 65 °C | 52.5% | 85% |
| 70 °C | 60% | 95.7% |
| 72 °C | 65% | 100% |
| 78 °C | 80% | 100% |
| 85 °C | 100% | 100% |

*Temperatura alvo* sets `target` (60 to 95 °C, empty for the factory value): the GPU temperature target the driver holds by lowering clocks, the same setting as *Temperatura de destino* in the NVIDIA App. `-fan` writes it with `nvmlDeviceSetTemperatureThreshold(NVML_TEMPERATURE_THRESHOLD_ACOUSTIC_CURR)`, clamped to the card's `ACOUSTIC_MIN` and `ACOUSTIC_MAX`, and writes it again when the driver resets it. Clearing it, or turning the control off, puts back `ACOUSTIC_MAX`. Cards that refuse the change show the NVML error on the page.

Speed is interpolated between points. It rises at once and falls only after the temperature drops 4 °C below the point that raised it. If Proprius is closed by force, the fans stay at the last speed set. NVML is the `nvml.dll` that ships with the NVIDIA driver (520 or newer); MSI Afterburner or other fan tools should not control the same card at the same time.

CPU core temperature needs a kernel driver that Windows does not ship. Proprius reads it from LibreHardwareMonitor when that app is open and falls back to ACPI thermal zones.

## Requirements

| | |
| --- | --- |
| Build | Go 1.24+ (standard library only), amd64 |
| Run | Windows 10 2004+ or 11, administrator rights, Microsoft Edge (Chrome or Brave as fallback); fan control: NVIDIA driver 520+ |

## Build

```
build.bat
```

```
sh build.sh
```

Output: `dist/Proprius.exe`. Windows resources (icon, version info, manifest with `requireAdministrator` and per-monitor DPI awareness) live in `cmd/proprius/rsrc_windows_amd64.syso`; regenerate with:

```
go run tools/winres/main.go
```

## Data

`%LOCALAPPDATA%\Proprius`

| Path | Content |
| --- | --- |
| `session.json` | Port and token of the running instance |
| `fan.json` | Fan control: on or off, mode, temperature target, normal and gaming curves |
| `fan-state.json` | Fan control: last temperature, fan target and speeds, temperature target and its range, written by `-fan` |
| `webview/` | Interface browser profile |

## Layout

| Path | Purpose |
| --- | --- |
| `cmd/proprius/` | Entry point: flags, wiring, window lifetime; Windows resources (`rsrc_windows_amd64.syso`) |
| `internal/api/` | HTTP routes and the event stream |
| `internal/fan/` | Fan control: settings, curves, temperature target, NVML bindings, the `-fan` loop and its status |
| `internal/computer/` | Computer name: validation, pending name, rename and restart |
| `internal/hardware/` | CPUID decoding, inventory model, native and CIM collection, live sampling, sensors and parsers; `*_windows.go` for PDH, D3DKMT, topology and displays, `platform_other.go` for tests on other systems |
| `internal/server/` | Local listener, JSON responses and the event hub |
| `internal/shell/` | Data folder, app window, unelevated launch, background instance, logon task, icon and dialogs |
| `internal/win32/` | Windows API bindings shared by the packages above |
| `scripts/` | Embedded PowerShell for CIM inventory and slow sensors |
| `web/` | Embedded interface |
| `assets/` | Icon sources |
| `tools/winres/` | Windows resource generator |

## License

Fonts: Geist, SIL Open Font License (`web/fonts/LICENSE.txt`).
