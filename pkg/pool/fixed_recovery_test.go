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

package pool_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/photowey/pool.go/pkg/pool"
)

type fixedMetricFunc func(pool.Metric)

func (f fixedMetricFunc) OnMetric(m pool.Metric) {
	f(m)
}

func TestFixedAcceptanceHookCanShutdown(t *testing.T) {
	var exec pool.Executor
	hook := fixedMetricFunc(func(m pool.Metric) {
		if m.Kind != "task_accepted" {
			return
		}
		stopped := make(chan error, 1)
		go func() {
			stopped <- exec.Shutdown(t.Context())
		}()
		select {
		case err := <-stopped:
			if err != nil {
				t.Errorf("shutdown: %v", err)
			}
		case <-time.After(time.Second):
			t.Error("shutdown blocked on submission lock while reporting acceptance")
		}
	})
	var err error
	exec, err = pool.NewFixed(1, pool.WithMetricsSink(hook))
	if err != nil {
		t.Fatal(err)
	}
	defer shutdownFixed(t, exec)
	if err := exec.Execute(pool.ExecuteRequest{
		Task: pool.Noop{},
	}); err != nil {
		t.Fatal(err)
	}
	if err := exec.Execute(pool.ExecuteRequest{
		Task: pool.Noop{},
	}); !errors.Is(err, pool.ErrClosed) {
		t.Fatalf("execute after shutdown: %v", err)
	}
}

type panicOnQueuedCancel struct {
	pool.Noop
}

func (panicOnQueuedCancel) CancelQueued(error) {
	panic("cancel callback")
}

func TestFixedRecoversQueuedCancelPanic(t *testing.T) {
	panics := make(chan pool.PanicRequest, 1)
	exec, err := pool.NewFixed(1, pool.WithQueueSize(1),
		pool.WithPanicHandler(fixedPanicRecorder{
			requests: panics,
		}))
	if err != nil {
		t.Fatal(err)
	}
	defer shutdownFixed(t, exec)
	started, release := make(chan struct{}), make(chan struct{})
	err = exec.Execute(pool.ExecuteRequest{
		Task: fixedBlockingTask{
			started: started,
			release: release,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	<-started
	ctx, cancel := context.WithCancel(t.Context())
	err = exec.Execute(pool.ExecuteRequest{
		Context: ctx,
		Name:    "queued",
		Task:    panicOnQueuedCancel{},
	})
	cancel()
	close(release)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case p := <-panics:
		if p.TaskName != "queued" || p.Recovered != "cancel callback" {
			t.Fatalf("unexpected panic: %+v", p)
		}
	case <-time.After(time.Second):
		t.Fatal("missing panic callback")
	}
	done := make(chan struct{})
	err = exec.Execute(pool.ExecuteRequest{
		Task: pool.RunnableFunc(func(context.Context) {
			close(done)
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker failed to handle next task")
	}
}

func TestSubmittedTaskPanicFailsFuture(t *testing.T) {
	exec := newTestExecutor(t)
	future, err := pool.Submit(t.Context(), exec, pool.Func[int](func(context.Context) (int, error) {
		panic("work failed")
	}))
	if err != nil {
		t.Fatal(err)
	}
	shutdownFixed(t, exec)
	result, ok := future.Result()
	if !ok || result.Canceled || result.Err == nil || result.Err.Error() != "executor: task panic: work failed" {
		t.Fatalf("task = %+v, ready = %t, want recovered task error", result, ok)
	}
}

func TestSubmittedObserverPanicReachesFixedPanicHandler(t *testing.T) {
	panics := make(chan pool.PanicRequest, 1)
	exec, err := pool.NewFixed(1, pool.WithPanicHandler(fixedPanicRecorder{
		requests: panics,
	}))
	if err != nil {
		t.Fatal(err)
	}
	release := make(chan struct{})
	future, err := pool.Submit(t.Context(), exec, pool.Func[int](func(context.Context) (int, error) {
		<-release
		return 42, nil
	}))
	if err != nil {
		close(release)
		shutdownFixed(t, exec)
		t.Fatal(err)
	}
	future.Observe(pool.ObserverFunc[int](func(pool.Result[int]) {
		panic("observer failed")
	}))
	close(release)
	shutdownFixed(t, exec)
	if result, ok := future.Result(); !ok || !result.OK() || result.Value != 42 {
		t.Errorf("task = %+v, ready = %t", result, ok)
	}
	select {
	case p := <-panics:
		if p.Recovered != "observer failed" {
			t.Errorf("unexpected panic: %+v", p)
		}
	default:
		t.Error("observer panic was lost after the task completed")
	}
}

func TestFixedMetricPanicPreservesAcceptance(t *testing.T) {
	panics := make(chan pool.PanicRequest, 1)
	hook := fixedMetricFunc(func(m pool.Metric) {
		if m.Kind == "task_accepted" {
			panic("metrics failed")
		}
	})
	exec, err := pool.NewFixed(1, pool.WithMetricsSink(hook),
		pool.WithPanicHandler(fixedPanicRecorder{
			requests: panics,
		}))
	if err != nil {
		t.Fatal(err)
	}
	defer shutdownFixed(t, exec)
	done := make(chan struct{})
	err = exec.Execute(pool.ExecuteRequest{
		Name: "accepted",
		Task: pool.RunnableFunc(func(context.Context) {
			close(done)
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	<-done
	select {
	case p := <-panics:
		if p.TaskName != "accepted" || p.Recovered != "metrics failed" {
			t.Fatalf("unexpected panic: %+v", p)
		}
	case <-time.After(time.Second):
		t.Fatal("missing panic callback")
	}
}
