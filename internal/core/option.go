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
	"fmt"
	"strings"
)

// RejectPolicy determines how admission behaves when the queue is full.
type RejectPolicy uint8

const (
	// RejectPolicyBlock waits for capacity, cancellation or shutdown.
	RejectPolicyBlock RejectPolicy = iota + 1
	// RejectPolicyReject returns ErrSaturated immediately.
	RejectPolicyReject
)

// Option configures one executor before any workers start.
type Option func(config *Config) error

// Config describes worker count, queue capacity, admission policy and hooks.
// Hook implementations can be shared across workers and submitters.
type Config struct {
	Size         int
	QueueSize    int
	Name         string
	RejectPolicy RejectPolicy
	PanicHandler PanicHandler
	MetricsSink  Sink
}

// WithQueueSize sets the number of buffered requests. Zero requires a direct
// handoff to a worker.
func WithQueueSize(size int) Option {
	return func(config *Config) error {
		if size < 0 {
			return fmt.Errorf("%w: queue size is negative", ErrInvalid)
		}
		config.QueueSize = size
		return nil
	}
}

// WithName sets the executor label used by metric and panic hooks.
func WithName(name string) Option {
	name = strings.TrimSpace(name)
	return func(config *Config) error {
		if name == "" {
			return fmt.Errorf("%w: executor name is empty", ErrInvalid)
		}
		config.Name = name
		return nil
	}
}

// WithRejectPolicy selects blocking admission or immediate rejection.
func WithRejectPolicy(policy RejectPolicy) Option {
	return func(config *Config) error {
		switch policy {
		case RejectPolicyBlock, RejectPolicyReject:
			config.RejectPolicy = policy
			return nil
		default:
			return fmt.Errorf("%w: invalid reject policy", ErrInvalid)
		}
	}
}

// WithPanicHandler installs a synchronous panic observer.
func WithPanicHandler(handler PanicHandler) Option {
	return func(config *Config) error {
		config.PanicHandler = handler
		return nil
	}
}

// WithMetricsSink installs a synchronous executor event sink.
func WithMetricsSink(sink Sink) Option {
	return func(config *Config) error {
		config.MetricsSink = sink
		return nil
	}
}
