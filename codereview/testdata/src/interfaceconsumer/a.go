package interfaceconsumer

type Reader interface{ Read() int } // want "interface Reader is implemented here by impl but used nowhere here"

type impl struct{}

func (impl) Read() int { return 0 }

type Used interface{ Use() }

type user struct{}

func (*user) Use() {}

func take(u Used) {}

type Lonely interface{ Nobody() }

type hidden interface{ Read() int }

type Empty interface{}

type Constraint interface {
	~int
	M()
}

type AliasInt = int

type Generic[T any] interface{ Get() T }

var unrelated int

// SecondUsed names Used again, as a distinct injection key: it defines no
// interface of its own.
type SecondUsed Used
