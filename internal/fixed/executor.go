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

package fixed

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/photowey/pool.go/internal/core"
)

// Fixed owns a bounded request queue and a fixed number of workers.
// A Fixed must be constructed by NewFixed and must not be copied.
type Fixed struct {
	config core.Config
	tasks  chan core.ExecuteRequest

	executeMu sync.RWMutex // Readers send requests. The writer closes the queue.
	closed    atomic.Bool
	stopping  chan struct{}
	workers   atomic.Int64
	drained   chan struct{}
}

var _ core.Executor = (*Fixed)(nil)

// NewFixed creates and starts a fixed-size goroutine pool.
func NewFixed(size int, opts ...core.Option) (*Fixed, error) {
	config := core.Config{
		Size:         size,
		QueueSize:    0,
		Name:         "pool",
		RejectPolicy: core.RejectPolicyBlock,
	}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(&config); err != nil {
			return nil, fmt.Errorf("applying fixed pool option: %w", err)
		}
	}
	if config.Size < 1 {
		return nil, fmt.Errorf("%w: pool size must be positive", core.ErrInvalid)
	}
	if config.QueueSize < 0 {
		return nil, fmt.Errorf("%w: queue size is negative", core.ErrInvalid)
	}

	exec := &Fixed{
		config:   config,
		tasks:    make(chan core.ExecuteRequest, config.QueueSize),
		stopping: make(chan struct{}),
		drained:  make(chan struct{}),
	}
	exec.workers.Store(int64(config.Size))
	for range config.Size {
		go exec.runLoop()
	}

	return exec, nil
}

// Execute admits one request under the queue policy. A nil error means the
// executor accepted the task. A queued request can still be canceled.
func (e *Fixed) Execute(request core.ExecuteRequest) error {
	if request.Context == nil {
		request.Context = context.Background()
	}
	if err := request.Context.Err(); err != nil {
		return err
	}
	if request.Task == nil {
		return fmt.Errorf("%w: runnable task is nil", core.ErrInvalid)
	}
	if e.closed.Load() {
		return core.ErrClosed
	}

	// Hooks may call back into Shutdown. Release the send lock first.
	err := e.enqueue(request)
	switch err {
	case nil:
		e.emitMetric("task_accepted", request, nil, 0)
	case core.ErrClosed:
		return err
	default:
		e.emitMetric("task_rejected", request, err, 0)
	}
	return err
}

func (e *Fixed) enqueue(request core.ExecuteRequest) error {
	e.executeMu.RLock()
	defer e.executeMu.RUnlock()
	if e.closed.Load() {
		return core.ErrClosed
	}

	switch e.config.RejectPolicy {
	case core.RejectPolicyReject:
		select {
		case e.tasks <- request:
			return nil
		default:
			return core.ErrSaturated
		}
	default:
		select {
		case e.tasks <- request:
			return nil
		case <-request.Context.Done():
			return request.Context.Err()
		case <-e.stopping:
			return core.ErrClosed
		}
	}
}

// Shutdown closes admission and waits for workers to drain accepted requests.
// Canceling ctx ends only this wait. Later calls can wait for the same drain.
func (e *Fixed) Shutdown(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if e.closed.CompareAndSwap(false, true) {
		// Wake blocked senders before waiting for exclusive queue access.
		close(e.stopping)
		e.executeMu.Lock()
		close(e.tasks)
		e.executeMu.Unlock()
	}

	select {
	case <-e.drained:
		e.emitMetric("executor_shutdown", core.ExecuteRequest{}, nil, 0)
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
