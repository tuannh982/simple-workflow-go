package workflow

import (
	"context"
	"github.com/tuannh982/simple-workflow-go/internal/workflow"
	"github.com/tuannh982/simple-workflow-go/pkg/types"
	"github.com/tuannh982/simple-workflow-go/pkg/utils/awaitable"
	"time"
)

// CallActivity schedules an activity and returns a handle. Call Await on the handle when the
// workflow needs the result.
func CallActivity[T any, R any](ctx context.Context, activity types.Activity[T, R], input *T) awaitable.Awaitable[*R] {
	workflowCtx := workflow.MustExtractWorkflowExecutionContext(ctx)
	promise := workflowCtx.WorkflowRuntime.ScheduleNewActivity(activity, input)
	return &AwaitableActivity[R]{
		Activity: activity,
		Promise:  promise,
	}
}

// WaitFor waits on a workflow timer relative to [GetCurrentTimestamp]. The delay is truncated
// to milliseconds.
func WaitFor(ctx context.Context, delay time.Duration) {
	workflowCtx := workflow.MustExtractWorkflowExecutionContext(ctx)
	fireAtTimestamp := workflowCtx.WorkflowRuntime.CurrentTimestamp + delay.Milliseconds()
	promise := workflowCtx.WorkflowRuntime.CreateTimer(fireAtTimestamp)
	a := &AwaitableTimer{
		Promise: promise,
	}
	_, _ = a.Await()
}

// WaitUntil waits on a workflow timer for the given absolute time at millisecond precision.
func WaitUntil(ctx context.Context, until time.Time) {
	workflowCtx := workflow.MustExtractWorkflowExecutionContext(ctx)
	fireAtTimestamp := until.UnixMilli()
	promise := workflowCtx.WorkflowRuntime.CreateTimer(fireAtTimestamp)
	a := &AwaitableTimer{
		Promise: promise,
	}
	_, _ = a.Await()
}

// SetVar records a named value for the workflow debugger. Setting the same name again replaces
// its value.
func SetVar[T any](ctx context.Context, name string, value T) {
	workflowCtx := workflow.MustExtractWorkflowExecutionContext(ctx)
	workflowCtx.UserDefinedVars[name] = value
}

// OnEvent registers a callback for events with the given name. Multiple callbacks run in
// registration order and receive the raw event bytes.
func OnEvent(ctx context.Context, eventName string, callback func([]byte)) {
	workflowCtx := workflow.MustExtractWorkflowExecutionContext(ctx)
	if _, ok := workflowCtx.EventCallbacks[eventName]; !ok {
		workflowCtx.EventCallbacks[eventName] = make([]func([]byte), 0)
	}
	workflowCtx.EventCallbacks[eventName] = append(workflowCtx.EventCallbacks[eventName], callback)
}

// AwaitEvent waits for an external event with the given name and returns its raw payload or an
// error.
func AwaitEvent(ctx context.Context, eventName string) ([]byte, error) {
	workflowCtx := workflow.MustExtractWorkflowExecutionContext(ctx)
	promise := workflowCtx.WorkflowRuntime.NewEventPromise(eventName)
	return promise.Await()
}
