package discover

import "reflect"

// DecodeHook documents a method found by reflection.
type DecodeHook[S, T any] interface {
	DecodeHook(S) (T, error)
}

// Unfound's method is looked up by another name.
type Unfound interface{ Missing() } // want `interface Unfound is neither used nor implemented in its own package; discover interfaces from concrete code instead of designing them first`

// ValueHook's method is looked up on a reflect.Value.
type ValueHook interface{ OnValue() }

const hookName = "OnValue"

type lookup struct{}

func (lookup) MethodByName(name string) bool { return false }

func parse(t reflect.Type, v reflect.Value, name string, l lookup) {
	_, _ = t.MethodByName("DecodeHook")
	_ = v.MethodByName(hookName)
	_, _ = t.MethodByName(name)
	_ = l.MethodByName("Missing")
	_, _ = t.MethodByName("Other")
	_ = t.NumMethod()
	_ = len("Missing")
}
