module github.com/HaleLinux/design

go 1.27

replace (
	github.com/HaleLinux/brand => ../brand
	github.com/HaleLinux/terminal => ../terminal
	github.com/HaleLinux/theme => ../theme
)

require (
	github.com/HaleLinux/brand v0.0.0
	github.com/HaleLinux/terminal v0.0.0
	github.com/HaleLinux/theme v0.0.0
	github.com/godbus/dbus/v5 v5.2.4
	golang.org/x/image v0.47.0
)

require golang.org/x/sys v0.49.0 // indirect
