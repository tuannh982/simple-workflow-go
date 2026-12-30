// Package worker builds workers that poll a backend for workflow or activity tasks.
package worker

import (
	"fmt"
	"github.com/google/uuid"
	"github.com/tuannh982/simple-workflow-go/pkg/backend"
	"github.com/tuannh982/simple-workflow-go/pkg/registry"
	"github.com/tuannh982/simple-workflow-go/pkg/utils/commons"
	"github.com/tuannh982/simple-workflow-go/pkg/worker/activity_worker"
	"go.uber.org/zap"
	"os"
)

// ActivityWorkersBuilder collects settings and functions for an activity worker.
type ActivityWorkersBuilder struct {
	logger             *zap.Logger
	name               string
	backend            backend.Backend
	activityWorkerOpts []func(options *activity_worker.ActivityWorkerOptions)
	activities         []any
}

// NewActivityWorkersBuilder creates an empty [ActivityWorkersBuilder].
func NewActivityWorkersBuilder() *ActivityWorkersBuilder {
	return &ActivityWorkersBuilder{
		activityWorkerOpts: make([]func(options *activity_worker.ActivityWorkerOptions), 0),
		activities:         make([]any, 0),
	}
}

// WithLogger sets the logger passed to the worker.
func (b *ActivityWorkersBuilder) WithLogger(logger *zap.Logger) *ActivityWorkersBuilder {
	b.logger = logger
	return b
}

// WithName sets the worker name. An empty name lets Build generate one from the hostname and a
// UUID.
func (b *ActivityWorkersBuilder) WithName(name string) *ActivityWorkersBuilder {
	b.name = name
	return b
}

// WithBackend sets the backend that supplies tasks and the data converter. Call it before
// Build.
func (b *ActivityWorkersBuilder) WithBackend(backend backend.Backend) *ActivityWorkersBuilder {
	b.backend = backend
	return b
}

// WithActivityWorkerOpts appends options to pass to the worker constructor in order.
func (b *ActivityWorkersBuilder) WithActivityWorkerOpts(opts ...func(options *activity_worker.ActivityWorkerOptions)) *ActivityWorkersBuilder {
	b.activityWorkerOpts = append(b.activityWorkerOpts, opts...)
	return b
}

// RegisterActivities adds activity functions to register when Build is called.
func (b *ActivityWorkersBuilder) RegisterActivities(activities ...any) *ActivityWorkersBuilder {
	b.activities = append(b.activities, activities...)
	return b
}

// Build registers the supplied functions and constructs a worker without starting it. It
// returns an error if registration fails.
func (b *ActivityWorkersBuilder) Build() (*activity_worker.ActivityWorker, error) {
	ar := registry.NewActivityRegistry()
	err := ar.RegisterActivities(b.activities...)
	if err != nil {
		return nil, err
	}
	name := b.name
	if name == "" {
		host := commons.GetOrElse(func() (string, error) { return os.Hostname() }, "unknown host")
		id := uuid.New()
		name = fmt.Sprintf("[%s] ActivityWorker %s", host, id.String())
	}
	aw := activity_worker.NewActivityWorker(name, b.backend, ar, b.backend.DataConverter(), b.logger, b.activityWorkerOpts...)
	return aw, nil
}
