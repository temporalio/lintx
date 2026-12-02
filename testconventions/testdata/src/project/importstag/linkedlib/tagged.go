//go:build test_dep

package linkedlib

import "project/importstag/tagonly"

var _ = tagonly.Check
