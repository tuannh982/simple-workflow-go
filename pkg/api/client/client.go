// Package client schedules workflows, reads results and sends events from outside a workflow.
package client

import (
	"context"
	"errors"
	"github.com/tuannh982/simple-workflow-go/internal/fn"
	"github.com/tuannh982/simple-workflow-go/pkg/backend"
	"github.com/tuannh982/simple-workflow-go/pkg/dto"
	"github.com/tuannh982/simple-workflow-go/pkg/dto/history"
	"github.com/tuannh982/simple-workflow-go/pkg/types"
	"time"
)

// WorkflowScheduleOptions identifies an execution and controls when it can start.
type WorkflowScheduleOptions struct {
	WorkflowID string
	Version    string
	// ScheduleToStartTimestamp is a Unix timestamp in milliseconds. Nil selects the current time.
	ScheduleToStartTimestamp *int64
}

// ScheduleWorkflow submits the input under the name of the workflow function. It returns after
// the backend handles the request, without waiting for the result.
func ScheduleWorkflow[T any, R any](
	ctx context.Context,
	backend backend.Backend,
	workflow types.Workflow[T, R],
	input *T,
	options WorkflowScheduleOptions,
) error {
	name := fn.GetFunctionName(workflow)
	return ScheduleWorkflowUnsafe(
		ctx,
		backend,
		name,
		input,
		options,
	)
}

// ScheduleWorkflowUnsafe schedules a workflow by name without checking that input matches its
// parameter type. Both scheduling functions panic if the data converter cannot marshal input.
func ScheduleWorkflowUnsafe(
	ctx context.Context,
	backend backend.Backend,
	workflowName string,
	input any,
	options WorkflowScheduleOptions,
) error {
	inputBytes, err := backend.DataConverter().Marshal(input)
	if err != nil {
		panic(err)
	}
	scheduleToStartTimestamp := time.Now().UnixMilli()
	if options.ScheduleToStartTimestamp != nil {
		scheduleToStartTimestamp = *options.ScheduleToStartTimestamp
	}
	executionStarted := &history.WorkflowExecutionStarted{
		Name:                     workflowName,
		Version:                  options.Version,
		Input:                    inputBytes,
		WorkflowID:               options.WorkflowID,
		ScheduleToStartTimestamp: scheduleToStartTimestamp,
	}
	return backend.CreateWorkflow(ctx, executionStarted)
}

// GetWorkflowResult reads the current execution status and encoded result from the backend
// without waiting for completion.
func GetWorkflowResult[T any, R any](
	ctx context.Context,
	backend backend.Backend,
	workflow types.Workflow[T, R],
	workflowID string,
) (*dto.WorkflowExecutionResult, error) {
	name := fn.GetFunctionName(workflow)
	return backend.GetWorkflowResult(ctx, name, workflowID)
}

// AwaitWorkflow polls every 500 milliseconds until stopCondition accepts the current result.
// It returns the decoded output, the workflow error and the polling or decoding error, in that
// order. Canceling ctx stops the wait without canceling the workflow.
func AwaitWorkflow[T any, R any](
	ctx context.Context,
	backend backend.Backend,
	workflow types.Workflow[T, R],
	workflowID string,
	stopCondition func(result *dto.WorkflowExecutionResult) bool,
) (*R, error, error) {
	name := fn.GetFunctionName(workflow)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		case <-ticker.C:
			result, err := backend.GetWorkflowResult(ctx, name, workflowID)
			if err != nil {
				return nil, nil, err
			}
			if stopCondition(result) {
				var wResult *R
				var wError error
				if result.Result != nil {
					ptr := fn.InitResult(workflow)
					err = backend.DataConverter().Unmarshal(*result.Result, ptr)
					if err != nil {
						return nil, nil, err
					}
					wResult = ptr.(*R)
				}
				if result.Error != nil {
					wError = errors.New(result.Error.Message)
				}
				return wResult, wError, nil
			}
		}
	}
}

// AwaitWorkflowResult uses [AwaitWorkflow] to wait for completed status. Check the third
// return value for a failure to retrieve the result, then the second for a workflow error.
func AwaitWorkflowResult[T any, R any](
	ctx context.Context,
	backend backend.Backend,
	workflow types.Workflow[T, R],
	workflowID string,
) (*R, error, error) {
	return AwaitWorkflow(ctx, backend, workflow, workflowID, func(result *dto.WorkflowExecutionResult) bool {
		return result.RuntimeStatus == string(dto.WorkflowRuntimeStatusCompleted)
	})
}

// SendWorkflowEvent appends an external event to the execution identified by workflowID. The
// workflow receives eventInput as raw bytes.
func SendWorkflowEvent(
	ctx context.Context,
	backend backend.Backend,
	workflowID string,
	eventName string,
	eventInput []byte,
) error {
	he := &history.HistoryEvent{
		ExternalEventReceived: &history.ExternalEventReceived{
			EventName: eventName,
			Input:     eventInput,
		},
	}
	return backend.AppendWorkflowEvent(ctx, workflowID, he)
}
