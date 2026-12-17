module github.com/krewire/ui

go 1.27.3

require (
	go.krewire.com/ui/node v0.0.0
	go.krewire.com/ui/styles v0.0.0
)

replace (
	go.krewire.com/core/errors => ../go/core/errors
	go.krewire.com/ui/node => ../go/ui/node
	go.krewire.com/ui/styles => ../go/ui/styles
)
