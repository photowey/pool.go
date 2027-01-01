// Copyright © 2026-present The Pool.go Authors. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package core

import (
	"context"
	"time"
)

// Sink receives synchronous events from submitters and workers. Implementations
// must tolerate concurrent calls and avoid blocking the worker reporting them.
type Sink interface {
	OnMetric(metric Metric)
}

// Metric records an executor event. QueueDepth is a snapshot, and Duration
// measures elapsed execution time on completion or panic.
type Metric struct {
	ExecutorName string
	TaskName     string
	Kind         string
	QueueDepth   int
	PoolSize     int
	Duration     time.Duration
	Err          error
}

// PanicHandler receives recovered task and hook panics. Handlers may run
// concurrently on submitting goroutines and workers.
type PanicHandler interface {
	HandlePanic(request PanicRequest)
}

// PanicHandlerFunc adapts a function to PanicHandler.
type PanicHandlerFunc func(request PanicRequest)

var _ PanicHandler = PanicHandlerFunc(nil)

// HandlePanic calls fn when configured.
func (fn PanicHandlerFunc) HandlePanic(request PanicRequest) {
	if fn != nil {
		fn(request)
	}
}

// PanicRequest identifies the task or hook that raised the recovered value.
type PanicRequest struct {
	Context      context.Context
	ExecutorName string
	TaskName     string
	Recovered    any
}
