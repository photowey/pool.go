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

// Package core defines the contracts shared by executor implementations and
// typed submission. An ExecuteRequest transfers work to the executor on
// successful admission. A Runnable handles execution, and QueuedCancelable
// lets a task resolve an outstanding result if cancellation prevents Run.
//
// Options configure worker and queue limits before startup. Metrics and panic
// handlers belong to the caller and can be invoked by concurrent workers.
package core
