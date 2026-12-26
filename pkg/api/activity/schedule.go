package activity

import (
	"context"
	"github.com/tuannh982/simple-workflow-go/internal/activity"
	"time"
)

// OverrideNextExecutionTime requests an absolute time for the next execution. It takes
// precedence over [OverrideBackoffDuration].
func OverrideNextExecutionTime(ctx context.Context, t time.Time) {
	activityCtx := activity.MustExtractActivityExecutionContext(ctx)
	activityCtx.UserDefinedNextExecutionTime = &t
}

// OverrideBackoffDuration sets the delay relative to the time the worker computes the next
// execution.
func OverrideBackoffDuration(ctx context.Context, delay time.Duration) {
	activityCtx := activity.MustExtractActivityExecutionContext(ctx)
	activityCtx.UserDefinedBackoffDuration = &delay
}
