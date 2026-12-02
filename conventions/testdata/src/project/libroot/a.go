package libroot

// The store depends on its driver wrapper, named client: the package has no
// server half, so it is no component root.
import _ "project/libroot/client"
