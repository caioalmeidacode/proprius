$ErrorActionPreference = 'SilentlyContinue'
[Console]::OutputEncoding = [Text.Encoding]::UTF8

function Day($d) { if ($d) { $d.ToString('yyyy-MM-dd') } else { '' } }
function Text($a) { if ($a) { (-join ($a | Where-Object { $_ -ne 0 } | ForEach-Object { [char]$_ })).Trim() } else { '' } }
function Section([scriptblock]$b) { try { & $b } catch { $null } }

$r = [ordered]@{}

$r.system = Section {
  $os = Get-CimInstance Win32_OperatingSystem
  $cs = Get-CimInstance Win32_ComputerSystem
  $cv = Get-ItemProperty 'HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion'
  $enc = Get-CimInstance Win32_SystemEnclosure | Select-Object -First 1
  $sb = $null
  try { $sb = [bool](Confirm-SecureBootUEFI -ErrorAction Stop) } catch { }
  [ordered]@{
    computer       = [string]$env:COMPUTERNAME
    user           = [string]$env:USERNAME
    os             = [string]$os.Caption
    version        = [string]$os.Version
    displayVersion = [string]$cv.DisplayVersion
    build          = [string]$os.BuildNumber
    ubr            = [int]$cv.UBR
    arch           = [string]$os.OSArchitecture
    installDate    = Day $os.InstallDate
    manufacturer   = [string]$cs.Manufacturer
    model          = [string]$cs.Model
    pcType         = [int]$cs.PCSystemType
    chassis        = [int[]]@($enc.ChassisTypes)
    firmware       = [string]$env:firmware_type
    secureBoot     = $sb
  }
}

$r.processors = Section {
  [object[]]@(Get-CimInstance Win32_Processor | ForEach-Object {
    [ordered]@{
      name           = ([string]$_.Name).Trim()
      manufacturer   = [string]$_.Manufacturer
      socket         = [string]$_.SocketDesignation
      cores          = [int]$_.NumberOfCores
      threads        = [int]$_.NumberOfLogicalProcessors
      maxMHz         = [int]$_.MaxClockSpeed
      caption        = [string]$_.Caption
      virtualization = [bool]$_.VirtualizationFirmwareEnabled
      voltage        = [int]$_.CurrentVoltage
    }
  })
}

$r.video = Section {
  [object[]]@(Get-CimInstance Win32_VideoController | ForEach-Object {
    [ordered]@{
      name       = [string]$_.Name
      vendor     = [string]$_.AdapterCompatibility
      driver     = [string]$_.DriverVersion
      driverDate = Day $_.DriverDate
      pnp        = [string]$_.PNPDeviceID
      processor  = [string]$_.VideoProcessor
      ram        = [uint64]$_.AdapterRAM
      status     = [string]$_.Status
    }
  })
}

$r.memory = Section {
  [object[]]@(Get-CimInstance Win32_PhysicalMemory | ForEach-Object {
    [ordered]@{
      slot         = ([string]$_.DeviceLocator).Trim()
      bank         = ([string]$_.BankLabel).Trim()
      manufacturer = ([string]$_.Manufacturer).Trim()
      part         = ([string]$_.PartNumber).Trim()
      serial       = ([string]$_.SerialNumber).Trim()
      capacity     = [uint64]$_.Capacity
      speed        = [int]$_.Speed
      configured   = [int]$_.ConfiguredClockSpeed
      type         = [int]$_.SMBIOSMemoryType
      form         = [int]$_.FormFactor
      voltage      = [int]$_.ConfiguredVoltage
      width        = [int]$_.DataWidth
    }
  })
}

$r.memoryArray = Section {
  $arr = @(Get-CimInstance Win32_PhysicalMemoryArray)
  [ordered]@{
    slots = [int](($arr | Measure-Object -Property MemoryDevices -Sum).Sum)
    maxKB = [uint64](($arr | Measure-Object -Property MaxCapacityEx -Sum).Sum)
  }
}

$r.board = Section {
  $bb = Get-CimInstance Win32_BaseBoard | Select-Object -First 1
  $bios = Get-CimInstance Win32_BIOS | Select-Object -First 1
  [ordered]@{
    manufacturer = ([string]$bb.Manufacturer).Trim()
    product      = ([string]$bb.Product).Trim()
    version      = ([string]$bb.Version).Trim()
    serial       = ([string]$bb.SerialNumber).Trim()
    biosVendor   = [string]$bios.Manufacturer
    biosVersion  = [string]$bios.SMBIOSBIOSVersion
    biosDate     = Day $bios.ReleaseDate
    smbios       = "$($bios.SMBIOSMajorVersion).$($bios.SMBIOSMinorVersion)"
  }
}

$r.tpm = Section {
  $t = Get-CimInstance -Namespace 'root\cimv2\security\microsofttpm' -ClassName Win32_Tpm | Select-Object -First 1
  if ($t) {
    [ordered]@{
      spec         = ([string]$t.SpecVersion).Split(',')[0].Trim()
      manufacturer = [string]$t.ManufacturerIdTxt
      version      = [string]$t.ManufacturerVersion
      enabled      = [bool]$t.IsEnabled_InitialValue
    }
  }
}

$r.disks = Section {
  $parts = @(Get-Partition)
  $vols = @(Get-Volume)
  [object[]]@(Get-PhysicalDisk | ForEach-Object {
    $d = $_
    $rel = $d | Get-StorageReliabilityCounter
    $num = [int]$d.DeviceId
    $letters = @($parts | Where-Object { $_.DiskNumber -eq $num -and $_.DriveLetter } | ForEach-Object { [string]$_.DriveLetter })
    [ordered]@{
      number       = $num
      model        = ([string]$d.FriendlyName).Trim()
      serial       = ([string]$d.SerialNumber).Trim()
      firmware     = ([string]$d.FirmwareVersion).Trim()
      size         = [uint64]$d.Size
      media        = [string]$d.MediaType
      bus          = [string]$d.BusType
      health       = [string]$d.HealthStatus
      spindle      = [uint64]$d.SpindleSpeed
      temperature  = [int]$rel.Temperature
      temperatureMax = [int]$rel.TemperatureMax
      wear         = [int]$rel.Wear
      powerOnHours = [int]$rel.PowerOnHours
      readErrors   = [int64]$rel.ReadErrorsTotal
      writeErrors  = [int64]$rel.WriteErrorsTotal
      volumes      = [object[]]@($vols | Where-Object { $_.DriveLetter -and ($letters -contains [string]$_.DriveLetter) } | ForEach-Object {
        [ordered]@{ letter = [string]$_.DriveLetter; label = [string]$_.FileSystemLabel; fs = [string]$_.FileSystem; size = [uint64]$_.Size; free = [uint64]$_.SizeRemaining }
      })
    }
  })
}

$r.networks = Section {
  $ips = @(Get-NetIPAddress)
  $routes = @(Get-NetRoute -DestinationPrefix '0.0.0.0/0')
  [object[]]@(Get-NetAdapter -Physical | ForEach-Object {
    $a = $_
    [ordered]@{
      name        = [string]$a.Name
      description = [string]$a.InterfaceDescription
      mac         = [string]$a.MacAddress
      status      = [string]$a.Status
      speed       = [uint64]$a.ReceiveLinkSpeed
      media       = [string]$a.PhysicalMediaType
      driver      = [string]$a.DriverVersion
      provider    = [string]$a.DriverProvider
      ipv4        = [string[]]@($ips | Where-Object { $_.InterfaceIndex -eq $a.ifIndex -and [string]$_.AddressFamily -eq 'IPv4' } | ForEach-Object { "$($_.IPAddress)/$($_.PrefixLength)" })
      ipv6        = [string[]]@($ips | Where-Object { $_.InterfaceIndex -eq $a.ifIndex -and [string]$_.AddressFamily -eq 'IPv6' -and -not ([string]$_.IPAddress).StartsWith('fe80') } | ForEach-Object { [string]$_.IPAddress })
      gateway     = [string](($routes | Where-Object { $_.InterfaceIndex -eq $a.ifIndex } | Select-Object -First 1).NextHop)
    }
  })
}

$r.monitors = Section {
  $params = @(Get-CimInstance -Namespace root\wmi -ClassName WmiMonitorBasicDisplayParams)
  [object[]]@(Get-CimInstance -Namespace root\wmi -ClassName WmiMonitorID | ForEach-Object {
    $m = $_
    $p = $params | Where-Object { $_.InstanceName -eq $m.InstanceName } | Select-Object -First 1
    [ordered]@{
      instance     = [string]$m.InstanceName
      name         = Text $m.UserFriendlyName
      manufacturer = Text $m.ManufacturerName
      product      = Text $m.ProductCodeID
      serial       = Text $m.SerialNumberID
      year         = [int]$m.YearOfManufacture
      widthCm      = [int]$p.MaxHorizontalImageSize
      heightCm     = [int]$p.MaxVerticalImageSize
    }
  })
}

$r.battery = Section {
  $b = Get-CimInstance Win32_Battery | Select-Object -First 1
  if ($b) {
    $st = Get-CimInstance -Namespace root\wmi -ClassName BatteryStaticData | Select-Object -First 1
    $fc = Get-CimInstance -Namespace root\wmi -ClassName BatteryFullChargedCapacity | Select-Object -First 1
    $cc = Get-CimInstance -Namespace root\wmi -ClassName BatteryCycleCount | Select-Object -First 1
    [ordered]@{
      name         = ([string]$b.Name).Trim()
      chemistry    = [int]$b.Chemistry
      design       = [uint64]$st.DesignedCapacity
      full         = [uint64]$fc.FullChargedCapacity
      cycles       = [int]$cc.CycleCount
      manufacturer = ([string]$st.ManufactureName).Trim()
      serial       = ([string]$st.SerialNumber).Trim()
      voltage      = [int]$b.DesignVoltage
    }
  }
}

$r.audio = Section {
  [object[]]@(Get-CimInstance Win32_SoundDevice | ForEach-Object {
    [ordered]@{ name = [string]$_.Name; manufacturer = [string]$_.Manufacturer; status = [string]$_.Status }
  })
}

[Console]::Out.Write(($r | ConvertTo-Json -Depth 6 -Compress))
