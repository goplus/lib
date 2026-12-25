/*
 * Copyright (c) 2024 The XGo Authors (xgo.dev). All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package bitcast

import "math"

func ToFloat64(v uintptr) float64 {
	return math.Float64frombits(uint64(v))
}

func ToFloat32(v uintptr) float32 {
	return math.Float32frombits(uint32(v))
}

func FromFloat64(v float64) uintptr {
	return uintptr(math.Float64bits(v))
}

func FromFloat32(v float32) uintptr {
	return uintptr(math.Float32bits(v))
}
