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

package drift

import (
	"fmt"
	"strings"
	"time"

	"github.com/prometheus/common/model"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/duration"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
)

const (
	bypassAfterPrefix = "bypassAfter:"
	minBypassAfter    = time.Minute
	// maxBypassAfter is 99y as model.ParseDuration reads it: years of 365 days.
	maxBypassAfter = 99 * 365 * 24 * time.Hour
)

// CheckAnnotation returns an error when the gravitee.io/drift-detection annotation of obj holds a value that is
// neither "false" nor a valid bypassAfter. Such a value is ignored: the global setting applies.
func CheckAnnotation(obj metav1.Object) error {
	value, ok := obj.GetAnnotations()[core.DriftDetectionAnnotation]
	if !ok || value == env.FalseString {
		return nil
	}
	if _, _, ok = bypassAfter(obj); ok {
		return nil
	}
	return fmt.Errorf("%s %q is ignored, the global setting applies: set \"false\" to turn drift detection off, or "+
		"\"bypassAfter: 72h\" (1m to 99y)", core.DriftDetectionAnnotation, value)
}

// Bypass tells whether the comparison is skipped for obj because it was last applied longer ago than its bypassAfter,
// and returns the warning saying so. Drift detection stays on otherwise: a secret template is still refused, since the
// write that follows stores an answer and the comparison resumes.
func Bypass(obj metav1.Object, lastAppliedAt *metav1.Time) (string, bool) {
	limit, text, ok := bypassAfter(obj)
	if !ok || lastAppliedAt.IsZero() {
		return "", false
	}
	age := time.Since(lastAppliedAt.Time)
	if age <= limit {
		return "", false
	}
	return fmt.Sprintf("drift detection bypassed: last applied %s ago, over the %s set by %s",
		duration.HumanDuration(age), text, core.DriftDetectionAnnotation), true
}

// bypassAfter reads "bypassAfter: <duration>", as a duration and as written. False for any other value, or for a
// duration out of bounds.
func bypassAfter(obj metav1.Object) (time.Duration, string, bool) {
	text, ok := strings.CutPrefix(obj.GetAnnotations()[core.DriftDetectionAnnotation], bypassAfterPrefix)
	if !ok {
		return 0, "", false
	}
	text = strings.TrimSpace(text)
	parsed, err := model.ParseDuration(text)
	limit := time.Duration(parsed)
	if err != nil || limit < minBypassAfter || limit > maxBypassAfter {
		return 0, "", false
	}
	return limit, text, true
}
