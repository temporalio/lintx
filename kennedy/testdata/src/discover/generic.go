package discover

// Future is implemented by the generic futureImpl, as common/future is.
type Future[T any] interface {
	Get() (T, error)
	Ready() bool
}

type futureImpl[T any] struct{ value T }

func (f *futureImpl[T]) Get() (T, error) { return f.value, nil }
func (f *futureImpl[T]) Ready() bool     { return true }

// Generator is implemented by a generic type with variadic methods.
type Generator[Req any] interface {
	Generate(req Req, extra ...int) Req
}

type callbackGenerator[Req any] struct{}

func (callbackGenerator[Req]) Generate(req Req, extra ...int) Req { return req }

// Closer is implemented by a generic type.
type Closer interface{ Close() error }

type pool[T any] struct{}

func (pool[T]) Close() error { return nil }

type Wrong[T any] interface { // want `interface Wrong is neither used nor implemented in its own package`
	Get() (T, error)
	Missing()
}

type Arity[T any] interface { // want `interface Arity is neither used nor implemented in its own package`
	Ready(T) bool
}

type Results[T any] interface { // want `interface Results is neither used nor implemented in its own package`
	Ready() (bool, T)
}

type Variadic[Req any] interface { // want `interface Variadic is neither used nor implemented in its own package`
	Generate(req Req, extra []int) Req
}

type Hook[S, T any] interface { // want `interface Hook is neither used nor implemented in its own package`
	ParseHook(S) (T, error)
}

type Shaped interface{ Work(int) } // want `interface Shaped is neither used nor implemented in its own package`

type alias = futureImpl[int]
