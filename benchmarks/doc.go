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

// Package benchmarks measures fixed-executor round trips and future operations.
//
// Each executor iteration waits for a task signal or a typed result. Setup and
// shutdown belong to the benchmark fixture. Future benchmarks isolate awaiting
// a settled value, completing a fresh promise and joining completed inputs.
package benchmarks
