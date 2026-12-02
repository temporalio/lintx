// Package importstag documents itself before its constraint.

//go:build test_dep

package importstag

import (
	"testing"

	"github.com/coder/quartz"
)

func Helper(t *testing.T) *quartz.Mock { return quartz.NewMock(t) }
