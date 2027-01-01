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

import "context"

// Executor owns admission and the lifetime of accepted requests. An Execute
// error leaves ownership with the caller. Shutdown stops further admission.
type Executor interface {
	Execute(request ExecuteRequest) error
	Shutdown(ctx context.Context) error
}

// ExecuteRequest binds a task to its execution context and optional metric name.
// Fixed treats a nil Context as context.Background().
type ExecuteRequest struct {
	Context context.Context
	Task    Runnable
	Name    string
}
