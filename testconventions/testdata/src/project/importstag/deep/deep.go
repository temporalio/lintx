// Package deep is linked into the tool binary through linkedlib.
package deep

import "github.com/coder/quartz"

func Run() {
	_ = quartz.NewMock // want "a file using github.com/coder/quartz.NewMock needs //go:build test_dep"
}
