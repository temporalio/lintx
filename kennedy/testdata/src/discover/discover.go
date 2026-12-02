package discover

type Designed interface{ Do() } // want `interface Designed is neither used nor implemented in its own package; discover interfaces from concrete code instead of designing them first`

type Used interface{ Do() }

func Run(u Used) { u.Do() }

type Implemented interface{ Work() }

type worker struct{}

func (worker) Work() {}

type PtrImplemented interface{ Go() }

type thing struct{}

func (*thing) Go() {}

type selfRef interface{ Next() selfRef }

type SelfRef interface{ Next() SelfRef } // want `interface SelfRef is neither used nor implemented in its own package; discover interfaces from concrete code instead of designing them first`

type Embeds interface{ Inner } // want `interface Embeds is neither used nor implemented in its own package; discover interfaces from concrete code instead of designing them first`

type Inner interface{ X() }

type Narrow interface{ A() } // want `interface Narrow is neither used nor implemented in its own package; discover interfaces from concrete code instead of designing them first`

type wide interface {
	A()
	B()
}

type TestUsed interface{ T() } // want `interface TestUsed is neither used nor implemented in its own package; discover interfaces from concrete code instead of designing them first`

type Plain struct{}

var _ wide
