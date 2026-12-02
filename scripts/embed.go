package scripts

import _ "embed"

//go:embed inventory.ps1
var Inventory string

//go:embed sensors.ps1
var Sensors string
