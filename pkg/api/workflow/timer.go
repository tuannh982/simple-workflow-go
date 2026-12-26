package workflow

import (
	"github.com/tuannh982/simple-workflow-go/internal/workflow"
)

// AwaitableTimer represents a timer created by the workflow runtime.
type AwaitableTimer struct {
	Promise *workflow.TimerPromise
}

// Await waits for the timer and returns nil and the timer error.
func (t *AwaitableTimer) Await() (any, error) {
	err := t.Promise.Await()
	return nil, err
}
