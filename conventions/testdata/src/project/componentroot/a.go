package componentroot

import (
	_ "project/componentroot/client/sub" // want "a component's root package must not import its own client package"
	_ "project/componentroot/server"     // want "a component's root package must not import its own server package"
	_ "project/componentroot/serverless"
	_ "project/other/server"
)
