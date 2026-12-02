package consumer

import (
	"testing"

	"example.com/modptr/filter"
	"example.com/modptr/hooks"
)

func TestApply(t *testing.T) {
	var unused hooks.Unused
	f := filter.Filter{}
	if f.Limit != nil || unused != nil {
		t.Fail()
	}
}
