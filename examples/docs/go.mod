module github.com/Poseidoncode/fish/examples/docs

go 1.26.0

require (
	github.com/Poseidoncode/fish v1.2.0
	github.com/Poseidoncode/fish/fishapp v0.1.0
	github.com/Poseidoncode/loaves v0.3.6
	golang.org/x/exp/shiny v0.0.0-20250408133849-7e4ce0ab07d0
)

require (
	gioui.org/shader v1.0.9 // indirect
	github.com/Poseidoncode/typesetting v0.3.8 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	github.com/jezek/xgb v1.1.1 // indirect
	github.com/yuin/goldmark v1.7.17 // indirect
	golang.org/x/exp v0.0.0-20250408133849-7e4ce0ab07d0 // indirect
	golang.org/x/image v0.43.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
)

replace (
	github.com/Poseidoncode/fish => ../..
	github.com/Poseidoncode/fish/fishapp => ../../fishapp
)
