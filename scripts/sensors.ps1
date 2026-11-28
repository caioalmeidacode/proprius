$ErrorActionPreference = 'SilentlyContinue'
[Console]::OutputEncoding = [Text.Encoding]::UTF8
$tick = 0
while ($true) {
  if (-not (Get-Process -Id $parentPid)) { exit }
  $o = [ordered]@{}
  $o.zones = [object[]]@(Get-CimInstance -Namespace root\wmi -ClassName MSAcpi_ThermalZoneTemperature | ForEach-Object {
    [ordered]@{ name = [string]$_.InstanceName; celsius = [math]::Round($_.CurrentTemperature / 10 - 273.15, 1) }
  })
  foreach ($ns in 'root\LibreHardwareMonitor', 'root\OpenHardwareMonitor') {
    $s = @(Get-CimInstance -Namespace $ns -ClassName Sensor)
    if ($s.Count -gt 0) {
      $o.monitor = [ordered]@{
        source   = $ns.Split('\')[1]
        hardware = [object[]]@(Get-CimInstance -Namespace $ns -ClassName Hardware | ForEach-Object { [ordered]@{ id = [string]$_.Identifier; name = [string]$_.Name; type = [string]$_.HardwareType } })
        sensors  = [object[]]@($s | ForEach-Object { [ordered]@{ parent = [string]$_.Parent; name = [string]$_.Name; type = [string]$_.SensorType; value = [double]$_.Value } })
      }
      break
    }
  }
  if ($tick % 10 -eq 0) {
    $o.disks = [object[]]@(Get-PhysicalDisk | ForEach-Object {
      $rel = $_ | Get-StorageReliabilityCounter
      [ordered]@{ number = [int]$_.DeviceId; temperature = [int]$rel.Temperature; wear = [int]$rel.Wear; powerOnHours = [int]$rel.PowerOnHours }
    })
  }
  $bs = Get-CimInstance -Namespace root\wmi -ClassName BatteryStatus | Select-Object -First 1
  if ($bs) {
    $o.battery = [ordered]@{ charge = [int]$bs.ChargeRate; discharge = [int]$bs.DischargeRate; voltage = [int]$bs.Voltage; remaining = [uint64]$bs.RemainingCapacity; online = [bool]$bs.PowerOnline; charging = [bool]$bs.Charging }
  }
  [Console]::Out.WriteLine(($o | ConvertTo-Json -Depth 5 -Compress))
  [Console]::Out.Flush()
  $tick++
  Start-Sleep -Seconds 3
}
