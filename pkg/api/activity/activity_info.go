// Package activity exposes the state and retry settings of an activity. These functions
// require the context supplied to the activity and panic without its execution state.
package activity

import (
	"context"
	"github.com/tuannh982/simple-workflow-go/internal/activity"
)

// ActivityInfo describes the workflow and attempt count of the current activity task.
type ActivityInfo struct {
	WorkflowID   string
	NumAttempted int
}

// GetActivityInfo returns a snapshot of the current activity task metadata.
func GetActivityInfo(ctx context.Context) *ActivityInfo {
	activityCtx := activity.MustExtractActivityExecutionContext(ctx)
	return &ActivityInfo{
		WorkflowID:   activityCtx.Task.WorkflowID,
		NumAttempted: activityCtx.Task.NumAttempted,
	}
}

// GetWorkflowID returns the ID of the workflow that scheduled this activity.
func GetWorkflowID(ctx context.Context) string {
	return GetActivityInfo(ctx).WorkflowID
}

// GetNumAttempted returns the attempt count recorded on this activity task.
func GetNumAttempted(ctx context.Context) int {
	return GetActivityInfo(ctx).NumAttempted
}
