// Copyright (C) 2015 The Gravitee team (http://gravitee.io)
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//         http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package template

import (
	"fmt"
	"io"
)

// maxOutput bounds what one string may compile to. A Secret or ConfigMap value is at most 1 MiB,
// so no string made of a few references comes close.
const maxOutput = 4 << 20

var errOutputTooLarge = fmt.Errorf("template output exceeds %d bytes", maxOutput)

// limitedWriter fails once more than n bytes have been written, which stops template execution.
type limitedWriter struct {
	w io.Writer
	n int
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	if len(p) > l.n {
		return 0, errOutputTooLarge
	}
	l.n -= len(p)
	return l.w.Write(p)
}
