package tailwind

import "github.com/egoist/mygo"

// Plugin exposes the package in MyGo's plugin registry. The class helpers work
// without registering the plugin; mygo.Use(tailwind.Plugin) is available for
// apps that want one declared plugin list.
var Plugin = mygo.Plugin{Name: "tailwind"}
