package flows

import "go.temporal.io/sdk/workflow"

func skippedother(workflow.Context) {
	go func() {}()
}
