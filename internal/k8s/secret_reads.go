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

package k8s

import (
	"context"
	"strings"

	coreV1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type secretReadsKey struct{}

type secretReads struct {
	values []string
}

// WithSecretReads returns a context in which every value of every Secret read is recorded, and a
// function returning the values recorded so far.
func WithSecretReads(ctx context.Context) (context.Context, func() []string) {
	reads := &secretReads{}
	return context.WithValue(ctx, secretReadsKey{}, reads), func() []string { return reads.values }
}

// RecordSecret records the values of secret in the recorder of ctx, if any.
func RecordSecret(ctx context.Context, secret *coreV1.Secret) {
	reads, ok := ctx.Value(secretReadsKey{}).(*secretReads)
	if !ok {
		return
	}
	for _, value := range secret.Data {
		if strings.TrimSpace(string(value)) != "" {
			reads.values = append(reads.values, string(value))
		}
	}
}

// RecordSecretReads returns a client recording the values of every Secret it reads in the
// recorder of the request context.
func RecordSecretReads(c client.Client) client.Client {
	return &recordingClient{Client: c}
}

type recordingClient struct {
	client.Client
}

func (c *recordingClient) Get(
	ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption,
) error {
	if err := c.Client.Get(ctx, key, obj, opts...); err != nil {
		return err
	}
	if secret, ok := obj.(*coreV1.Secret); ok {
		RecordSecret(ctx, secret)
	}
	return nil
}

func (c *recordingClient) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	if err := c.Client.List(ctx, list, opts...); err != nil {
		return err
	}
	if secrets, ok := list.(*coreV1.SecretList); ok {
		for i := range secrets.Items {
			RecordSecret(ctx, &secrets.Items[i])
		}
	}
	return nil
}
