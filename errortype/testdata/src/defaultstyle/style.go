package defaultstyle

import (
	"errors"
	"io/fs"
)

func matches(err error) bool {
	return errors.As(err, new(*fs.PathError))
}
