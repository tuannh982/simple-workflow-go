package activity

import (
	"context"
	"github.com/tuannh982/simple-workflow-go/internal/activity"
)

// GetState returns the last non-nil update for this execution, or the state supplied with the
// task if no update is pending.
func GetState(ctx context.Context) []byte {
	activityCtx := activity.MustExtractActivityExecutionContext(ctx)
	return activityCtx.GetStateData()
}

// UpdateState sets the pending activity state. The bytes are retained without copying. Passing
// nil discards the pending update.
func UpdateState(ctx context.Context, update []byte) {
	activityCtx := activity.MustExtractActivityExecutionContext(ctx)
	activityCtx.UpdatedStateData = update
}
