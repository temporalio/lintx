package flows

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

func custom() {}

func usesClock(workflow.Context) {
	_ = time.Now()
}

func callsHelper(workflow.Context) {
	helper()
}

func helper() {
	custom()
}
