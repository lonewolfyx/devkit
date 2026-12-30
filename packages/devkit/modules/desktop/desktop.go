// Package desktop defines the boundary between DevKit's Go services and AppKit.
package desktop

import (
	"context"

	"github.com/egoist/mygo/native"
)

//go:generate go tool mygo native check .

//mygo:native
type Workspace interface {
	native.View
	Connect(backend Backend)
	SetTitleBar(height, controlsWidth int)
	Navigate(destination string)
}

type Backend interface {
	Catalog() []Product
	Environment(ctx context.Context) (EnvironmentInfo, error)
	Verify(ctx context.Context, key string) (string, error)
	Jobs() []Job
	Start(key string) error
	Cancel(key string) error
	ClearFinished() error
}

type Product struct {
	Key, Name, Group, GroupSymbol, Subtitle, Summary, Vendor, Website string
	BundleIDs, AppNames                                               []string
	Command, BrewPackage, JetCode                                     string
	Cask, RequiresAdmin                                               bool
}

type EnvironmentInfo struct {
	Commands              map[string]string
	Brew, Arch, Downloads string
}

type Job struct {
	Key, State, Message, File string
	Done, Total               int64
	Started                   int64
}
