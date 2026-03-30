//go:build !dev

package main

import (
	"io/fs"

	"github.com/kerwin612/reef/console"
)

func init() {
	sub, err := fs.Sub(console.DistFS, "dist")
	if err != nil {
		panic("failed to access embedded console: " + err.Error())
	}
	consoleFS = sub
}
