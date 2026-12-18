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

package template_test

import (
	"context"
	"strings"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/dictionary"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/template"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

// 1 MiB values, the most a Secret or ConfigMap holds: five of them exceed the 4 MiB output cap.
const largeValueSize = 1 << 20

var _ = Describe("Template grammar", func() {
	var (
		ctx             context.Context
		prevEnableTempl bool
	)

	BeforeEach(func() {
		ctx = context.Background()
		prevEnableTempl = env.Config.EnableTemplating
		env.Config.EnableTemplating = true

		scheme := runtime.NewScheme()
		Expect(clientgoscheme.AddToScheme(scheme)).To(Succeed())
		Expect(v1alpha1.AddToScheme(scheme)).To(Succeed())

		k8s.RegisterClient(fake.NewClientBuilder().
			WithScheme(scheme).
			WithObjects(
				&corev1.Secret{
					ObjectMeta: metav1.ObjectMeta{Name: "creds", Namespace: testNamespace},
					Data:       map[string][]byte{"token": []byte("s3cret")},
				},
				&corev1.ConfigMap{
					ObjectMeta: metav1.ObjectMeta{Name: "settings", Namespace: testNamespace},
					Data: map[string]string{
						"url":   "https://backend",
						"large": strings.Repeat("x", largeValueSize),
					},
				},
			).
			Build())
	})

	AfterEach(func() {
		env.Config.EnableTemplating = prevEnableTempl
	})

	compile := func(value string) (string, error) {
		dict := &v1alpha1.Dictionary{
			TypeMeta: metav1.TypeMeta{
				APIVersion: v1alpha1.GroupVersion.String(),
				Kind:       "Dictionary",
			},
			ObjectMeta: metav1.ObjectMeta{Name: "grammar-dict", Namespace: testNamespace},
			Spec: v1alpha1.DictionarySpec{
				Type: dictionary.Type{
					Name:           "grammar-dict",
					DictionaryType: dictionary.ManualType,
					Manual: &dictionary.ManualSpec{
						Properties: map[string]string{"value": value},
					},
				},
			},
		}
		err := template.Compile(ctx, dict, false)
		return dict.Spec.Manual.Properties["value"], err
	}

	DescribeTable("compiles the supported forms",
		func(value, expected string) {
			compiled, err := compile(value)
			Expect(err).ToNot(HaveOccurred())
			Expect(compiled).To(Equal(expected))
		},
		Entry("plain text", "no template here", "no template here"),
		Entry("secret with backticks", "[[ secret `creds/token` ]]", "s3cret"),
		Entry("secret with quotes", `[[ secret "creds/token" ]]`, "s3cret"),
		Entry("configmap", `[[ configmap "settings/url" ]]`, "https://backend"),
		Entry("text around references",
			`Bearer [[ secret "creds/token" ]] at [[ configmap "settings/url" ]]`,
			"Bearer s3cret at https://backend"),
		Entry("trim markers", `a [[- secret "creds/token" -]] b`, "as3cretb"),
		Entry("comment", `[[/* note */]]x`, "x"),
		Entry("escaped delimiters", `[[ "[[" ]] id [[ "]]" ]]`, "[[ id ]]"),
	)

	DescribeTable("refuses the rest of the template language",
		func(value, message string) {
			_, err := compile(value)
			Expect(err).To(MatchError(And(
				ContainSubstring(message),
				ContainSubstring(`only [[ secret "name/key" ]] and [[ configmap "name/key" ]] are`),
			)))
		},
		Entry("range", `[[ range 1000000000000 ]][[ end ]]`, "template range is not supported"),
		Entry("if", `[[ if true ]]x[[ end ]]`, "template if is not supported"),
		Entry("with", `[[ with "x" ]]x[[ end ]]`, "template with is not supported"),
		Entry("printf", `[[ printf "%0999999999d" 0 ]]`, "is not supported"),
		Entry("pipeline", `[[ secret "creds/token" | printf "%s" ]]`, "is not supported"),
		Entry("piped string", `[[ "x" | printf "%s" ]]`, "is not supported"),
		Entry("variable", `[[ $x := secret "creds/token" ]][[ $x ]]`, "is not supported"),
		Entry("variable declaration", `[[ $x := secret "creds/token" ]]`, "is not supported"),
		Entry("parenthesised call", `[[ (secret "creds/token") ]]`, "is not supported"),
		Entry("reference with a computed name", `[[ secret (print "creds/" "token") ]]`, "is not supported"),
		Entry("field access", `[[ .x ]]`, "is not supported"),
		Entry("define", `[[ define "t" ]]x[[ end ]]`, "template definitions are not supported"),
		Entry("block", `[[ block "t" . ]]x[[ end ]]`, "template definitions are not supported"),
	)

	It("refuses an output above 4 MiB", func() {
		_, err := compile(strings.Repeat(`[[ configmap "settings/large" ]]`, 5))
		Expect(err).To(MatchError(ContainSubstring("template output exceeds 4194304 bytes")))
	})

	It("compiles an output of 4 MiB", func() {
		compiled, err := compile(strings.Repeat(`[[ configmap "settings/large" ]]`, 4))
		Expect(err).ToNot(HaveOccurred())
		Expect(compiled).To(HaveLen(4 * largeValueSize))
	})
})
