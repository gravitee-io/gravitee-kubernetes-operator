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
	bypassAfterKeyword = "bypassAfter"
	minBypassAfter     = time.Minute
	// maxBypassAfter is 99y as model.ParseDuration reads it: years of 365 days.
	maxBypassAfter = 99 * 365 * 24 * time.Hour
)

// AnnotationWarning says why the gravitee.io/drift-detection annotation of obj has no effect, empty when it has one or
// when nobody needs to know. "true" never turns drift detection on: it warns only when the global setting leaves it
// off. A value that cannot be read warns only when drift detection is globally on, since it relaxes nothing otherwise.
func AnnotationWarning(obj metav1.Object) string {
	value, ok := obj.GetAnnotations()[core.DriftDetectionAnnotation]
	if !ok || value == env.FalseString {
		return ""
	}
	globallyOn := env.Config.DriftDetection.Enabled
	if value == env.TrueString {
		if globallyOn {
			return ""
		}
		return fmt.Sprintf("%s: \"true\" has no effect, drift detection is off in the operator configuration",
			core.DriftDetectionAnnotation)
	}
	if _, _, valid := bypassAfter(obj); valid || !globallyOn {
		return ""
	}
	return fmt.Sprintf("%s: %q is ignored, drift detection stays on: use \"false\" or \"bypassAfter 72h\" (1m to 99y)",
		core.DriftDetectionAnnotation, value)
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

// bypassAfter reads "bypassAfter <duration>", as a duration and as written. False for any other value, or for a
// duration out of bounds.
func bypassAfter(obj metav1.Object) (time.Duration, string, bool) {
	fields := strings.Fields(obj.GetAnnotations()[core.DriftDetectionAnnotation])
	if len(fields) != 2 || fields[0] != bypassAfterKeyword {
		return 0, "", false
	}
	text := fields[1]
	parsed, err := model.ParseDuration(text)
	limit := time.Duration(parsed)
	if err != nil || limit < minBypassAfter || limit > maxBypassAfter {
		return 0, "", false
	}
	return limit, text, true
}
