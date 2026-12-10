package constructorname

import "go.uber.org/fx"

type Registry struct{}
type Buffer struct{}
type TokenToken struct{}
type Worker struct{}

var NewRegistry = "cache"

func NewLocal() *Registry    { return &Registry{} }
func NewRemote() *TokenToken { return &TokenToken{} }
func NewDefault() *Buffer    { return &Buffer{} }
func NewBackground() *Worker { return &Worker{} }

var _ = fx.Provide(NewDefault, fx.Annotate(NewBackground))

type Pool struct{}

func NewShared() *Pool { return &Pool{} } // want "NewShared returns Pool; name it NewPool"

var _ = fx.Provide(NewShared)
var _ = NewShared()
