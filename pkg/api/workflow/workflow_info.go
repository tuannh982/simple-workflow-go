package workflow

import (
	"context"
	"github.com/tuannh982/simple-workflow-go/internal/workflow"
	"time"
)

// WorkflowInfo describes a workflow execution and its current replay state.
type WorkflowInfo struct {
	WorkflowID                        string
	Version                           string
	WorkflowExecutionStartedTimestamp time.Time
	CurrentTimestamp                  time.Time
	IsReplaying                       bool
}

// GetWorkflowInfo returns a snapshot of the current workflow execution.
func GetWorkflowInfo(ctx context.Context) *WorkflowInfo {
	workflowCtx := workflow.MustExtractWorkflowExecutionContext(ctx)
	return &WorkflowInfo{
		WorkflowID:                        workflowCtx.WorkflowRuntime.Task.WorkflowID,
		Version:                           workflowCtx.WorkflowRuntime.Version,
		WorkflowExecutionStartedTimestamp: time.UnixMilli(workflowCtx.WorkflowRuntime.WorkflowExecutionStartedTimestamp),
		CurrentTimestamp:                  time.UnixMilli(workflowCtx.WorkflowRuntime.CurrentTimestamp),
		IsReplaying:                       workflowCtx.WorkflowRuntime.IsReplaying,
	}
}

// GetVersion returns the version recorded for this execution.
func GetVersion(ctx context.Context) string {
	return GetWorkflowInfo(ctx).Version
}

// GetWorkflowExecutionStartedTimestamp returns the start time recorded for this execution.
func GetWorkflowExecutionStartedTimestamp(ctx context.Context) time.Time {
	return GetWorkflowInfo(ctx).WorkflowExecutionStartedTimestamp
}

// GetCurrentTimestamp reads the workflow clock. Use it in place of time.Now when a decision
// must be reproducible during replay.
func GetCurrentTimestamp(ctx context.Context) time.Time {
	return GetWorkflowInfo(ctx).CurrentTimestamp
}

// IsReplaying reports whether the runtime is replaying recorded workflow history.
func IsReplaying(ctx context.Context) bool {
	return GetWorkflowInfo(ctx).IsReplaying
}
