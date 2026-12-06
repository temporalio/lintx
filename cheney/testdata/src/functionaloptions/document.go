package functionaloptions

import "time"

// A struct tagged for a configuration file decoder is the file's schema:
// callers decode it, they do not build an empty one to get the defaults.

type FileConfig struct {
	URL               string        `yaml:"url"`
	CloseIdleInterval time.Duration `yaml:"closeIdleInterval"`
	internal          int
}

func NewFromFile(config *FileConfig) error {
	if config.CloseIdleInterval != 0 {
		go func() {}()
	}
	return nil
}

type JSONOptions struct {
	Port int `json:"port"`
}

func NewFromJSON(options JSONOptions) {
	if options.Port == 0 {
		options.Port = 1
	}
}

type TaggedSettings struct {
	Port int `db:"port" mapstructure:"port"`
}

func NewFromMap(settings *TaggedSettings) {
	if settings.Port == 0 {
		settings.Port = 1
	}
}

type OtherTagOptions struct {
	Port int `db:"port"`
}

func NewOtherTag(options OtherTagOptions) { // want "NewOtherTag takes optional settings as a struct; use functional options"
	if options.Port == 0 {
		options.Port = 1
	}
}
