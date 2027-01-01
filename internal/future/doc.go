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

// Package future separates a producer's right to complete a Promise from
// the read-only Future shared with consumers. The first completion publishes
// one result and closes Done. Observers run synchronously after publication,
// including observers registered after the result is available.
//
// All and AllOf wait for every input. Any and AnyOf publish the first success
// or join the errors after all inputs fail. Aggregation uses observers, so
// pending inputs need no dedicated waiting goroutines.
package future
