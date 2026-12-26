// Package workflow provides operations for workflow functions. Pass the context supplied by
// the workflow worker. A context without the workflow execution state causes a panic.
package workflow

import (
	"github.com/tuannh982/simple-workflow-go/internal/workflow"
)

// AwaitableActivity represents a scheduled activity whose result has type *R.
type AwaitableActivity[R any] struct {
	Activity any
	Promise  *workflow.ActivityPromise
}

// Await waits for the activity and returns its typed result and error.
func (t *AwaitableActivity[R]) Await() (*R, error) {
	ptr, err := t.Promise.Await()
	if ptr == nil {
		return nil, err
	} else {
		return ptr.(*R), err
	}
}
