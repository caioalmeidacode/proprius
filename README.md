# Proprius

Hardware viewer for Windows: processor, graphics, memory, motherboard, storage, network, displays, battery, audio and sensors in one window, with live usage, clocks and temperatures, and an on-screen monitor for games.

## Sources

| Part | Static data | Live data |
| --- | --- | --- |
| Processor | CPUID (assembly), `GetLogicalProcessorInformationEx`, `Win32_Processor` | `% Processor Utility` and `% Processor Performance` counters, Ryzen temperature and energy registers through PawnIO |
| Graphics | D3DKMT adapter info, `Win32_VideoController` | `GPU Engine` and `GPU Adapter Memory` counters, D3DKMT adapter and node perf data, NVML, NVAPI (hotspot) |
| Memory | `Win32_PhysicalMemory`, `Win32_PhysicalMemoryArray` | `GlobalMemoryStatusEx`, `GetPerformanceInfo` |
| Motherboard | `Win32_BaseBoard`, `Win32_BIOS`, `Win32_Tpm`, Secure Boot | — |
| Storage | `MSFT_PhysicalDisk`, `MSFT_StorageReliabilityCounter`, partitions and volumes | `PhysicalDisk` counters, reliability counters |
| Network | `MSFT_NetAdapter`, IP addresses and routes | `Network Interface` counters |
| Displays | `WmiMonitorID`, `WmiMonitorBasicDisplayParams`, `EnumDisplaySettings` | — |
| Battery | `Win32_Battery`, `BatteryStaticData`, `BatteryFullChargedCapacity`, `BatteryCycleCount` | `GetSystemPowerStatus`, `BatteryStatus` |
| Sensors | — | ACPI thermal zones, LibreHardwareMonitor or OpenHardwareMonitor WMI when running |

Graphics lists render adapters only: software adapters such as the Microsoft Basic Render Driver and indirect display adapters are skipped.

## Interface

Every part is on one screen, with its live values. Selecting a part opens everything known about it; the arrows go to the next one and `Esc` comes back.

| Part | On the screen |
| --- | --- |
| Processor | Usage and its last minute and a half, clock, temperature, power, load of each thread |
| Graphics card | Usage, temperature, hotspot (NVIDIA), power, clocks, fan, VRAM. Integrated graphics get a smaller place beside a dedicated card |
| Memory | In use, load, available, cached, committed, modules |
| Storage | Read, write, activity and temperature of each drive, free space of each volume |
| Network | Download and upload of each connected adapter |
| Motherboard, displays, sensors, sound, battery | Main facts and values |

## Computer name

The pencil beside the name of the computer sets the machine name with `SetComputerNameExW(ComputerNamePhysicalDnsHostname)`: up to 15 letters, digits or hyphens, not only digits, no hyphen at either end. Windows applies it at the next restart; until then the top bar shows the pending name (`ComputerName` against `ActiveComputerName` in the registry) and offers *Restart now* (`shutdown /r /t 5`).

## On-screen monitor

*On-screen monitor*, on the top bar or with `M`, shows or hides a click-through panel on the top left corner of the primary display. It has no settings, always starts off and closes with the Proprius window; minimizing the window keeps it on.

| Block | Values |
| --- | --- |
| Game | FPS and frame time of the last second, a graph of the last 120 frames; 1% low, minimum, average and maximum of the last minute. Shown while the window in front presents at least 5 frames per second |
| Graphics | Usage, temperature, hotspot (NVIDIA), core and memory clocks, VRAM, power; the dedicated card when there is one |
| Processor | Usage, temperature (when a processor sensor is available), clock, power |
| Memory | Load, used and total |

The panel is a topmost layered window drawn with `UpdateLayeredWindow`, twice per second. Nothing is injected into the game. The panel is black and white over translucent black, with what is behind it blurred by the Windows compositor (`SetWindowCompositionAttribute`, `ACCENT_ENABLE_BLURBEHIND`); without that call the background is darker instead.

It goes back above the window in front whenever that window changes, and checks its place on every redraw: if the front window is still above it, it leaves and re-enters the topmost group, then asks Windows to put that window right below it, at most five times.

Exclusive fullscreen is the exception: the game owns the display and Windows composes nothing over it. Proprius recognizes it (the game sends flips to `DxgKrnl` with no composition history) and shows *Not visible in* beside the switch, with the way out:

| Cause | Way out |
| --- | --- |
| Fullscreen optimizations off (`AppCompatFlags\Layers` or `GameConfigStore`) | *Turn them back on* restores the Windows default |
| OpenGL or Vulkan driver path | NVIDIA setting that presents through a DXGI swapchain |
| Any other | Borderless mode in the game |

FPS comes from an ETW session named `Proprius Frames`:

| Provider | Events | Games |
| --- | --- | --- |
| `Microsoft-Windows-DXGI` | 42, 55 | Direct3D 10 to 12 |
| `Microsoft-Windows-D3D9` | 1 | Direct3D 9 |
| `Microsoft-Windows-DxgKrnl` | 184 | OpenGL and Vulkan |
| `Microsoft-Windows-DxgKrnl` | 168, 252, 171 | Exclusive fullscreen detection |

The text is drawn from glyph atlases of the Geist fonts, one per screen scale. Regenerate `internal/overlay/glyphs/` (Python with `fonttools`, `brotli` and `pillow`) with:

```
python tools/glyphs/make.py
```

## Fan control removed

Earlier builds could drive the NVIDIA fans from a `Proprius` scheduled task. The first start of this build undoes it: stops the background instance, deletes the task, hands the fans and the temperature target back to the card and deletes `fan.json`. Proprius no longer changes any hardware setting, starts with Windows or stays in the background.

## Processor temperature and power

The sensor is inside the processor and Windows has no API for it. On AMD Ryzen (families 17h to 1Ah) Proprius reads it through [PawnIO](https://pawnio.eu), a signed kernel driver installed separately. *Turn on the reading*, on the processor sheet, installs it with `winget install --id namazso.PawnIO`; nothing is installed without that click.

| Value | Register |
| --- | --- |
| Temperature | SMN `0x59800`, bits 31 to 21 in steps of 0.125 °C, minus 49 °C when the extended range is on and minus the Tctl offset of the first Ryzen X and Threadripper models |
| Power | MSR `0xC001029B` (package energy) over time, in units of MSR `0xC0010299` |

Reads are serialized with other monitors by the `Global\Access_PCI` mutex. Without PawnIO, and on other processors, the values come from LibreHardwareMonitor when it exposes them. ACPI thermal zones are listed under the sensors but never used for the processor: many boards report a fixed value there.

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

Output: `dist/Proprius.exe`. Windows resources (icon, version info, manifest with `requireAdministrator` and per-monitor DPI awareness) live in `cmd/proprius/rsrc_windows_amd64.syso`; regenerate with:

```
go run tools/winres/main.go
```

## Signing

`build.bat` signs the executable as `carnaleffigy` with a certificate of its own, created by the first build on the machine and shared by every app. `build.sh` signs only where the key exists.

| Path | Content |
| --- | --- |
| `%APPDATA%\carnaleffigy\signing.key` | Private key, encrypted for the Windows user (DPAPI); never leaves the machine |
| `%APPDATA%\carnaleffigy\carnaleffigy.cer` | Public certificate |

`tools\sign\trust.bat` installs the certificate as trusted (administrator, once per PC). On another PC, copy the `.cer` there and drop it on `trust.bat`. Without that step Windows shows the publisher as unknown.

The version is fixed at `33.25.12.7` in `tools/winres/main.go`.

## Data

`%LOCALAPPDATA%\Proprius`

| Path | Content |
| --- | --- |
| `session.json` | Port and token of the running instance |
| `webview/` | Interface browser profile |

## Layout

| Path | Purpose |
| --- | --- |
| `cmd/proprius/` | Entry point: flags, wiring, window lifetime; Windows resources (`rsrc_windows_amd64.syso`) |
| `internal/api/` | HTTP routes and the event stream |
| `internal/legacy/` | Removes what the old fan control left on the computer |
| `internal/nvapi/` | NVAPI bindings: NVIDIA hotspot, from the undocumented thermal sensors call; RTX 50 cards do not report it |
| `internal/nvml/` | NVML bindings: NVIDIA sensors, factory cooling |
| `internal/computer/` | Computer name: validation, pending name, rename and restart |
| `internal/hardware/` | CPUID decoding, inventory model, native and CIM collection, live sampling, sensors and parsers; `*_windows.go` for PDH, D3DKMT, topology and displays, `platform_other.go` for tests on other systems |
| `internal/frames/` | FPS: ETW session, per-process frame history and statistics |
| `internal/fullscreen/` | Windows fullscreen optimizations: state and restore |
| `internal/overlay/` | On-screen monitor: panel content, drawing, glyph atlases, window |
| `internal/pawnio/` | PawnIO device, setup and the signed `AMDFamily17` module |
| `internal/server/` | Local listener, JSON responses and the event hub |
| `internal/shell/` | Data folder, app window, unelevated launch, icon and dialogs |
| `internal/win32/` | Windows API bindings shared by the packages above |
| `scripts/` | Embedded PowerShell for CIM inventory and slow sensors |
| `web/` | Embedded interface: `hw.js` draws the animated parts; `house.css` is the style shared by every app (type, buttons, panels, bars), `app.css` the layout of this one |
| `assets/` | Icon sources |
| `tools/glyphs/` | Glyph atlas generator |
| `tools/winres/` | Windows resource generator |
| `tools/sign/` | Authenticode signer and the certificate installer (`trust.bat`) |

## License

Fonts: Geist, Geist Mono and Geist Pixel, SIL Open Font License (`web/fonts/LICENSE.txt`). `internal/pawnio/modules/AMDFamily17.bin`: [PawnIO.Modules](https://github.com/namazso/PawnIO.Modules) 0.2.8, LGPL 2.1 (`internal/pawnio/modules/COPYING`).
