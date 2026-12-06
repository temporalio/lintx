package flows

import "go.temporal.io/sdk/workflow"

func skippedskip(workflow.Context) {
	go func() {}()
}
