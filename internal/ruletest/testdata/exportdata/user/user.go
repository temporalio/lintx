package user

import "example.com/exportdata/dep"

// G calls dep.F.
func G() { dep.F() }
