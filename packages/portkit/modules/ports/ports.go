// Package ports defines the boundary between PortKit's Go services and AppKit.
package ports

import (
	"context"

	"github.com/egoist/mygo/native"
)

//go:generate go tool mygo native check .

//mygo:native
type Manager interface {
	native.View
	Connect(backend Backend)
	FocusSearch()
	Refresh()
}

type Backend interface {
	Ports(ctx context.Context) (Snapshot, error)
	Terminate(ctx context.Context, listener Listener) (string, error)
}

type Snapshot struct {
	Listeners []Listener
	RawLines  int
}

type Listener struct {
	Port, PID                                             int
	Process, Address, Proto, Family, Executable, Identity string
	Directory                                             string
	CanStop                                               bool
}
