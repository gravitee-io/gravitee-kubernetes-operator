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

package k8s_test

import (
	"context"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	coreV1 "k8s.io/api/core/v1"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

var _ = Describe("Recording Secret reads", func() {
	var cli client.Client

	BeforeEach(func() {
		cli = k8s.RecordSecretReads(fake.NewClientBuilder().WithObjects(
			&coreV1.Secret{
				ObjectMeta: metaV1.ObjectMeta{Name: "creds", Namespace: "default"},
				Data:       map[string][]byte{"user": []byte("alice"), "password": []byte("s3cret")},
			},
			&coreV1.ConfigMap{
				ObjectMeta: metaV1.ObjectMeta{Name: "settings", Namespace: "default"},
				Data:       map[string]string{"url": "https://apim.example.com"},
			},
		).Build())
	})

	It("records every value of a Secret read with Get", func() {
		ctx, reads := k8s.WithSecretReads(context.Background())

		Expect(cli.Get(ctx, types.NamespacedName{Name: "creds", Namespace: "default"}, &coreV1.Secret{})).To(Succeed())

		Expect(reads()).To(ConsistOf("alice", "s3cret"))
	})

	It("records every value of the Secrets read with List", func() {
		ctx, reads := k8s.WithSecretReads(context.Background())

		Expect(cli.List(ctx, &coreV1.SecretList{}, client.InNamespace("default"))).To(Succeed())

		Expect(reads()).To(ConsistOf("alice", "s3cret"))
	})

	It("records no empty or whitespace-only value", func() {
		ctx, reads := k8s.WithSecretReads(context.Background())

		k8s.RecordSecret(ctx, &coreV1.Secret{Data: map[string][]byte{
			"empty": {}, "space": []byte(" "), "newline": []byte("\n"), "token": []byte("s3cret"),
		}})

		Expect(reads()).To(ConsistOf("s3cret"))
	})

	It("records nothing for other kinds", func() {
		ctx, reads := k8s.WithSecretReads(context.Background())

		Expect(cli.Get(ctx, types.NamespacedName{Name: "settings", Namespace: "default"}, &coreV1.ConfigMap{})).To(Succeed())

		Expect(reads()).To(BeEmpty())
	})

	It("reads Secrets as usual when no recorder is set", func() {
		secret := &coreV1.Secret{}

		Expect(cli.Get(context.Background(), types.NamespacedName{Name: "creds", Namespace: "default"}, secret)).To(Succeed())

		Expect(secret.Data).To(HaveKey("password"))
	})
})
