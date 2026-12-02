package functionaloptions

import (
	"crypto/tls"

	"go.uber.org/dig"
	"go.uber.org/fx"
)

type ServerOptions struct{ Port int }

type Config struct{}

type FuncOption func()

type ModeOption int

type Server struct{}

func NewServer(addr string, options ServerOptions) *Server { // want "NewServer takes optional settings as a struct; use functional options"
	if options.Port == 0 {
		options.Port = 8080
	}
	return nil
}

// An Options struct of required parameters, with no defaults, is not
// optional settings.
func NewRequired(addr string, options ServerOptions) *Server {
	if options.Port == 0 {
		panic("port required")
	}
	_ = options.Port
	return nil
}

// Another package's struct is a value the constructor passes on.
func NewTransport(tlsConfig *tls.Config) {
	if tlsConfig != nil {
		tlsConfig = tlsConfig.Clone()
	}
}

func NewClient(config *Config) {} // a Config it only uses is required configuration

func NewThing(name string) {}

func newHidden(config Config) {}

func Build(config Config) {}

func NewFn(option FuncOption) {}

func NewMode(mode ModeOption) {}

func NewSlice(values []int) {}

func (o *ServerOptions) WithPort(port int) *ServerOptions { // want "setter WithPort returns its receiver; use functional options"
	o.Port = port
	return o
}

func (o ServerOptions) WithValue(port int) ServerOptions { // want "setter WithValue returns its receiver"
	o.Port = port
	return o
}

func (o *ServerOptions) Maybe(flag int) *ServerOptions { // want "setter Maybe returns its receiver"
	if flag > 0 {
		return o
	}
	return nil
}

func (o *ServerOptions) Copy() *ServerOptions { return &ServerOptions{} }

func (o *ServerOptions) Value() int { return o.Port }

func (o *ServerOptions) Pair() (*ServerOptions, error) { return o, nil }

func (o *ServerOptions) Apply() {}

func (*ServerOptions) Unnamed() *ServerOptions { return nil }

func (s *Server) With() *Server { return s }

func (o *ServerOptions) Alias() *ServerOptions {
	x := o
	return x
}

func (o *ServerOptions) Closure() *ServerOptions {
	f := func() (int, int) { return 1, 2 }
	_, _ = f()
	return nil
}

// Config structs a constructor only uses or stores are required
// configuration.
type ESConfig struct {
	Version string
	Timeout int
}

type HistorySettings struct{ Shards int }

type Engine struct{ config *ESConfig }

func NewEngine(config *ESConfig) *Engine { return &Engine{config: config} }

func NewVersioned(config *ESConfig) error {
	switch config.Version {
	case "v8":
		return nil
	}
	return nil
}

func NewValidated(config *ESConfig) error {
	if config == nil {
		return nil
	}
	return nil
}

func NewCompared(config *ESConfig) {
	if config.Timeout == 5 {
		config.Timeout = 6
	}
	if config.Version != "v8" {
		config.Version = "v8"
	}
	if config.Timeout > 0 {
		config.Timeout = 1
	}
	if len(config.Version) == 0 {
		config.Version = "v8"
	}
}

// A Config the constructor fills in defaults for holds optional settings.
func NewDefaulted(config *ESConfig) { // want "NewDefaulted takes optional settings as a struct"
	if config == nil {
		config = &ESConfig{}
	}
}

func NewFieldDefault(settings HistorySettings) { // want "NewFieldDefault takes optional settings as a struct"
	if 0 == settings.Shards {
		settings.Shards = 1
	}
}

func NewStringDefault(config ESConfig) { // want "NewStringDefault takes optional settings as a struct"
	if config.Version == "" {
		config.Version = "v8"
	}
}

func NewDelegating(config *ESConfig) { // want "NewDelegating takes optional settings as a struct"
	applyDefaults(1, config)
}

func applyDefaults(n int, config *ESConfig) {
	if config.Timeout == 0 {
		config.Timeout = n
	}
	applyDefaults(n, config)
}

func NewForwarding(config *ESConfig) {
	store(config.Version, config)
	store("", &ESConfig{})
	other := config
	store("", other)
	describe(config)
}

func store(version string, config *ESConfig) {}

func describe(configs ...*ESConfig) {}

func NewOther(config *ESConfig, other *ESConfig) { // want "NewOther takes optional settings as a struct"
	if other == nil {
		other = &ESConfig{}
	}
	if config.Timeout == 0 || config == other {
		return
	}
}

func NewRecursive(config *ESConfig) {
	recurse(config)
}

func recurse(config *ESConfig) { recurse(config) }

func NewUnnamed(*ESConfig) {}

// HandlerOptions is filled by the dependency injector with required
// dependencies; it is not optional settings.
type HandlerOptions struct {
	fx.In

	Config *Config
}

func NewHandler(opts HandlerOptions) *Server {
	if opts.Config == nil {
		opts.Config = &Config{}
	}
	return nil
}

type DigOptions struct {
	dig.In
}

func NewDigHandler(opts *DigOptions) *Server {
	if opts == nil {
		opts = &DigOptions{}
	}
	return nil
}

// OutOptions embeds another type of fx, and In types of other packages are
// not the injector's.
type OutOptions struct {
	fx.Out
	In
	Port int
}

type In struct{}

func NewOut(opts OutOptions) *Server { // want "NewOut takes optional settings as a struct"
	if opts.Port == 0 {
		opts.Port = 1
	}
	return nil
}

func NewNamed(opts struct{ fx.In }) *Server { return nil }

func NewFunc(opts FuncOption) *Server { return nil }

// A named non-struct option type is not a settings struct.
func (m ModeOption) Next() ModeOption { return m }

// forTrace derives a config inside the package; it is no API.
func (o ServerOptions) forTrace(port int) ServerOptions {
	o.Port = port
	return o
}
