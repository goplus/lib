//go:build llgo

/*
 * Copyright (c) 2026 The XGo Authors (xgo.dev). All rights reserved.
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

package c_test

import (
	"strings"
	"testing"

	"github.com/goplus/lib/c"
)

func TestSrcFileLine(t *testing.T) {
	f1, f2 := c.SRC_FILE, c.SRC_FILE
	l1 := c.SRC_LINE
	l2 := c.SRC_LINE

	if f1 == nil || f2 == nil {
		t.Fatal("c.SRC_FILE returned nil")
	}
	if f1 != f2 {
		t.Fatal("c.SRC_FILE pointers from the same file were not deduplicated")
	}
	if got := c.GoString(f1); !strings.HasSuffix(got, "file_line_llgo_test.go") {
		t.Fatalf("c.SRC_FILE = %q, want suffix %q", got, "file_line_llgo_test.go")
	}
	if l1 <= 0 || l2 != l1+1 {
		t.Fatalf("unexpected c.SRC_LINE sequence: l1=%d, l2=%d", l1, l2)
	}

//line virtual_file_line.go:420
	vf, vl := c.SRC_FILE, c.SRC_LINE
	if got := c.GoString(vf); !strings.HasSuffix(got, "virtual_file_line.go") {
		t.Fatalf("overridden c.SRC_FILE = %q, want suffix %q", got, "virtual_file_line.go")
	}
	if vl != 420 {
		t.Fatalf("overridden c.SRC_LINE = %d, want 420", vl)
	}
}
