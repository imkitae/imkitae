-- IPC setup for CLI access
pcall(hs.ipc.cliInstall)

local FRemap = require('foundation_remapping')
local remapper = FRemap.new()
remapper:remap('capslock', 'f18')
remapper:register()

hs.loadSpoon('MoveWindow')
spoon.MoveWindow:bindHotkeys({
	up = { {"ctrl", "alt"}, "up" },
	down = { {"ctrl", "alt"}, "down" },
	left = { {"ctrl", "alt"}, "left" },
	right = { {"ctrl", "alt"}, "right" },
	full = { {"ctrl", "alt"}, "f" },
	center = { {"ctrl", "alt"}, "d" },
	small = { {"ctrl", "alt"}, "s" },
})

hs.loadSpoon('HomeAndOut')
spoon.HomeAndOut:bindHotkeys({
	toggle = { {"cmd", "shift"}, "home" }
})

-- --------------------------
-- # Boilerplate
-- --------------------------
-- hs.loadSpoon('FooBar')
-- spoon.FooBar:bindHotkeys({
-- 	foo = { {"cmd", "shift"}, "1" }
-- 	bar = { {"cmd", "shift"}, "2" }
-- })
