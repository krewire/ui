module github.com/krewire/ui/web

go 1.27.3

require (
	github.com/krewire/ui/css v0.1.0
	pkg.krewire.com/go/kiw v0.1.0
	github.com/krewire/ui/ts v0.1.0
)

replace (
	github.com/krewire/ui/css => ../css
	pkg.krewire.com/go/kiw => ../../go/kiw
	github.com/krewire/ui/ts => ../ts
)
