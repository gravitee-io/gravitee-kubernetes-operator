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

package framework

import (
	"time"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/drift"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func annotated(value string) *v1alpha1.Dictionary {
	d := &v1alpha1.Dictionary{}
	d.Annotations = map[string]string{core.DriftDetectionAnnotation: value}
	return d
}

var _ = Describe("The drift detection annotation", func() {
	DescribeTable("accepts",
		func(value string) {
			Expect(drift.CheckAnnotation(annotated(value))).To(Succeed())
		},
		Entry("false", "false"),
		Entry("hours", "bypassAfter: 72h"),
		Entry("days", "bypassAfter: 3d"),
		Entry("several units", "bypassAfter: 1d12h"),
		Entry("no space after the colon", "bypassAfter:72h"),
		Entry("the lower bound", "bypassAfter: 1m"),
		Entry("the upper bound", "bypassAfter: 99y"),
	)

	It("accepts a resource without it", func() {
		Expect(drift.CheckAnnotation(&v1alpha1.Dictionary{})).To(Succeed())
	})

	DescribeTable("refuses",
		func(value string) {
			Expect(drift.CheckAnnotation(annotated(value))).To(MatchError(And(
				ContainSubstring("gravitee.io/drift-detection"),
				ContainSubstring("the global setting applies"),
			)))
		},
		Entry("true: it no longer turns drift detection on", "true"),
		Entry("an empty value", ""),
		Entry("another word", "off"),
		Entry("another case", "False"),
		Entry("a duration alone", "72h"),
		Entry("no duration", "bypassAfter:"),
		Entry("a duration without a unit", "bypassAfter: 72"),
		Entry("an unknown unit", "bypassAfter: 72hours"),
		Entry("a negative duration", "bypassAfter: -72h"),
		Entry("zero", "bypassAfter: 0"),
		Entry("just under the lower bound", "bypassAfter: 59s999ms"),
		Entry("just over the upper bound", "bypassAfter: 99y1ms"),
		Entry("a duration that overflows", "bypassAfter: 300y"),
	)

	ago := func(d time.Duration) *metav1.Time { return new(metav1.NewTime(time.Now().Add(-d))) }

	It("bypasses a resource last applied longer ago than bypassAfter, and says so", func() {
		warning, bypassed := drift.Bypass(annotated("bypassAfter: 72h"), ago(80*time.Hour))

		Expect(bypassed).To(BeTrue())
		Expect(warning).To(Equal(
			"drift detection bypassed: last applied 3d8h ago, over the 72h set by gravitee.io/drift-detection"))
	})

	DescribeTable("bypasses nothing",
		func(obj *v1alpha1.Dictionary, lastAppliedAt *metav1.Time) {
			_, bypassed := drift.Bypass(obj, lastAppliedAt)

			Expect(bypassed).To(BeFalse())
		},
		Entry("when the last write is recent enough", annotated("bypassAfter: 72h"), ago(71*time.Hour)),
		Entry("when no write is recorded", annotated("bypassAfter: 1m"), nil),
		Entry("when the recorded time is zero", annotated("bypassAfter: 1m"), &metav1.Time{}),
		Entry("when the duration is invalid", annotated("bypassAfter: 30s"), ago(80*time.Hour)),
		Entry("without the annotation", &v1alpha1.Dictionary{}, ago(80*time.Hour)),
	)
})
