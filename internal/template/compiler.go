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
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"text/template"
	"text/template/parse"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	util "sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	v1 "k8s.io/api/core/v1"
	kErrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/sets"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// example my-configmap/key1.
const ksPropertyLength = 2

type ctxKey string

const objectIDCtxKey = ctxKey("gravitee.io/templating/objectId")
const objectAnnotationKey = ctxKey("gravitee.io/templating/annotationKey")
const resolvedSecretsKey = ctxKey("gravitee.io/templating/resolvedSecrets")
const templatedFieldsKey = ctxKey("gravitee.io/templating/templatedFields")
const totalReferenceKey = "gravitee.io/references"

func Compile(ctx context.Context, obj client.Object, updateObjectMetadata bool) error {
	if !env.Config.EnableTemplating {
		return nil
	}
	u, err := runtime.DefaultUnstructuredConverter.ToUnstructured(obj)
	if err != nil {
		return fmt.Errorf("failed to convert object to unstructured: %w", err)
	}
	return doCompile(
		context.WithValue(
			context.
				WithValue(ctx, objectIDCtxKey, getUnstructuredObjectID(u)),
			objectAnnotationKey, getObjectAnnotationName(u),
		),
		obj,
		updateObjectMetadata,
	)
}

// WithSecretRecorder returns a context in which every value a secret template resolves to is
// recorded, and a function returning the values recorded so far.
func WithSecretRecorder(ctx context.Context) (context.Context, func() []string) {
	secrets := new([]string)
	return context.WithValue(ctx, resolvedSecretsKey, secrets), func() []string { return *secrets }
}

// WithFieldRecorder returns a context in which the path of every field holding a template is recorded,
// and a function returning the paths recorded so far, sorted and without duplicates.
func WithFieldRecorder(ctx context.Context) (context.Context, func() []string) {
	fields := new([]string)
	return context.WithValue(ctx, templatedFieldsKey, fields), func() []string {
		recorded := slices.Clone(*fields)
		slices.Sort(recorded)
		return slices.Compact(recorded)
	}
}

func recordField(ctx context.Context, path string) {
	if fields, ok := ctx.Value(templatedFieldsKey).(*[]string); ok {
		*fields = append(*fields, path)
	}
}

// holdsAction tells a string holding a template from plain text.
func holdsAction(tree *parse.Tree) bool {
	if tree == nil || tree.Root == nil {
		return false
	}
	for _, node := range tree.Root.Nodes {
		if node.Type() != parse.NodeText {
			return true
		}
	}
	return false
}

// notFoundError keeps the short message of a missing Secret or ConfigMap and the Kubernetes error
// behind it, so that callers can tell a missing source from a failure to read it.
type notFoundError struct {
	message string
	cause   error
}

func (e notFoundError) Error() string { return e.message }

func (e notFoundError) Unwrap() error { return e.cause }

func notFound(kind, ns, name string, cause error) error {
	return gerrors.NewResolveRefError(notFoundError{fmt.Sprintf("%s [%s/%s] not found", kind, ns, name), cause})
}

// missingKey reports a key absent from an existing Secret or ConfigMap as a missing source, like the
// Secret or ConfigMap itself, so that drift can tell it apart from a failure to read it.
func missingKey(kind, key, ns, name string) error {
	cause := kErrors.NewNotFound(schema.GroupResource{Resource: kind + "s"}, name)
	return notFoundError{fmt.Sprintf("key [%s] not found in %s [%s/%s]", key, kind, ns, name), cause}
}

func recordSecret(ctx context.Context, value string) {
	if secrets, ok := ctx.Value(resolvedSecretsKey).(*[]string); ok {
		*secrets = append(*secrets, value)
	}
}

func doCompile(ctx context.Context, obj client.Object, updateObjectMetadata bool) error {
	c, err := traverse(ctx, obj, updateObjectMetadata)
	if err != nil {
		return err
	}
	objData, ok := c.(map[string]interface{})
	if !ok {
		return fmt.Errorf("traverse returned %T instead of map[string]interface{}", obj)
	}

	return runtime.DefaultUnstructuredConverter.FromUnstructured(objData, obj)
}

// ReleaseReferences removes templating annotations and finalizers from Secrets and ConfigMaps
// that still reference obj. obj must be the live object from the mutate func.
func ReleaseReferences(ctx context.Context, obj client.Object) error {
	if !env.Config.EnableTemplating {
		return nil
	}
	if obj.GetDeletionTimestamp().IsZero() {
		return nil
	}

	u, err := runtime.DefaultUnstructuredConverter.ToUnstructured(obj)
	if err != nil {
		return fmt.Errorf("failed to convert object to unstructured: %w", err)
	}

	objID := getUnstructuredObjectID(u)
	ns := obj.GetNamespace()
	annotationKey := getObjectAnnotationName(u)
	releaseCtx := context.WithValue(
		context.WithValue(ctx, objectIDCtxKey, objID),
		objectAnnotationKey, annotationKey,
	)

	secretList := &v1.SecretList{}
	if err := k8s.GetClient().List(ctx, secretList, client.InNamespace(ns)); err != nil {
		return err
	}
	for i := range secretList.Items {
		sec := &secretList.Items[i]
		if !referencesObject(sec, annotationKey, objID) {
			continue
		}
		if err := releaseFromSource(releaseCtx, sec); err != nil {
			return err
		}
	}

	configMapList := &v1.ConfigMapList{}
	if err := k8s.GetClient().List(ctx, configMapList, client.InNamespace(ns)); err != nil {
		return err
	}
	for i := range configMapList.Items {
		cm := &configMapList.Items[i]
		if !referencesObject(cm, annotationKey, objID) {
			continue
		}
		if err := releaseFromSource(releaseCtx, cm); err != nil {
			return err
		}
	}

	return nil
}

func exec(ctx context.Context, path, text, ns string, updateObjectMetadata bool) (string, error) {
	funcMap := map[string]interface{}{
		"configmap": func(name string) (string, error) {
			return resolveConfigmap(ctx, ns, name, updateObjectMetadata)
		},
		"secret": func(name string) (string, error) {
			return resolveSecret(ctx, ns, name, updateObjectMetadata)
		},
	}

	t, err := template.New("gko").Funcs(template.FuncMap(funcMap)).Delims("[[", "]]").Parse(text)
	if err != nil {
		return "", err
	}
	if holdsAction(t.Tree) {
		recordField(ctx, path)
	}

	buf := new(bytes.Buffer)
	writer := bufio.NewWriter(buf)
	if err = t.Execute(writer, make(map[string]string)); err != nil {
		uErr := errors.Unwrap(errors.Unwrap(err))
		return "", uErr
	}

	if err = writer.Flush(); err != nil {
		return "", err
	}

	return buf.String(), nil
}

func resolveConfigmap(ctx context.Context, ns, name string, updateObjectMetadata bool) (string, error) {
	if name == "" {
		return "", fmt.Errorf("empty configmap name")
	}

	sp := strings.Split(name, "/")
	if len(sp) != ksPropertyLength {
		return "", fmt.Errorf("wrong configmap name. Example my-configmap/key1")
	}

	name = sp[0]
	nn := types.NamespacedName{Namespace: ns, Name: name}
	cm := new(v1.ConfigMap)
	cli := k8s.GetClient()

	err := cli.Get(ctx, nn, cm)
	if kErrors.IsNotFound(err) {
		return "", notFound("configmap", ns, name, err)
	}

	if err != nil {
		return "", err
	}

	key := sp[1]
	v := cm.Data[key]
	if v == "" {
		return "", missingKey("configmap", key, ns, name)
	}
	if !updateObjectMetadata {
		return v, nil
	}

	_, updated, err := updateAnnotation(ctx, cm, false)
	if err != nil {
		return "", err
	}

	if updated {
		updateFinalizer(ctx, cm, false)
		if err := k8s.Update(ctx, cm); err != nil {
			return "", err
		}
	}

	return v, nil
}

func resolveSecret(ctx context.Context, ns, name string, updateObjectMetadata bool) (string, error) {
	if name == "" {
		return "", fmt.Errorf("empty secret name")
	}

	sp := strings.Split(name, "/")
	if len(sp) != ksPropertyLength {
		return "", fmt.Errorf("wrong secret name. Example my-secret/key1")
	}

	name = sp[0]
	nn := types.NamespacedName{Namespace: ns, Name: name}
	sec := new(v1.Secret)
	cli := k8s.GetClient()

	err := cli.Get(ctx, nn, sec)
	if kErrors.IsNotFound(err) {
		return "", notFound("secret", ns, name, err)
	}

	if err != nil {
		return "", err
	}

	key := sp[1]
	v := sec.Data[key]
	if len(v) == 0 {
		return "", missingKey("secret", key, ns, name)
	}
	recordSecret(ctx, string(v))

	if !updateObjectMetadata {
		return string(v), nil
	}

	_, updated, err := updateAnnotation(ctx, sec, false)
	if err != nil {
		return "", err
	}

	if updated {
		updateFinalizer(ctx, sec, false)
		if err := k8s.Update(ctx, sec); err != nil {
			return "", err
		}
	}

	return string(v), nil
}

func updateFinalizer(_ context.Context, obj client.Object, unreferenced bool) {
	if unreferenced && util.ContainsFinalizer(obj, core.TemplatingFinalizer) {
		util.RemoveFinalizer(obj, core.TemplatingFinalizer)
		return
	}

	if !util.ContainsFinalizer(obj, core.TemplatingFinalizer) {
		util.AddFinalizer(obj, core.TemplatingFinalizer)
	}
}

func updateAnnotation(ctx context.Context, obj client.Object, release bool) (int, bool, error) {
	annotationKey, _ := ctx.Value(objectAnnotationKey).(string)
	objID, _ := ctx.Value(objectIDCtxKey).(string)
	annotationValue, ok := obj.GetAnnotations()[annotationKey]
	if !ok {
		annotationValue = "[]"
	}
	totalReferenceString, ok := obj.GetAnnotations()[totalReferenceKey]
	if !ok {
		totalReferenceString = "0"
	}
	totalReference, err := strconv.Atoi(totalReferenceString)
	if err != nil {
		return 0, false, err
	}
	values := make([]string, 0)
	if err := json.Unmarshal([]byte(annotationValue), &values); err != nil {
		return totalReference, false, err
	}

	updated := false
	valueSet := sets.New(values...)
	if release {
		updated = true
		if totalReference > 0 {
			totalReference--
		}
		valueSet.Delete(objID)
	} else if !valueSet.Has(objID) {
		updated = true
		totalReference++
		valueSet.Insert(objID)
	}

	if updated {
		b, err := json.Marshal(sets.List(valueSet))
		if err != nil {
			return totalReference, false, err
		}
		if obj.GetAnnotations() == nil {
			obj.SetAnnotations(make(map[string]string))
		}

		obj.GetAnnotations()[annotationKey] = string(b)
		obj.GetAnnotations()[totalReferenceKey] = fmt.Sprintf("%v", totalReference)
		return totalReference, true, nil
	}

	return totalReference, false, nil
}

func getUnstructuredObjectID(unstructured map[string]interface{}) string {
	metadata, _ := unstructured["metadata"].(map[string]interface{})
	ns := metadata["namespace"]
	name := metadata["name"]
	return fmt.Sprintf("%v/%v", ns, name)
}

func getObjectAnnotationName(unstructured map[string]interface{}) string {
	kind := unstructured["kind"]
	return "gravitee.io/" + strings.ToLower(fmt.Sprintf("%v", kind)) + "s"
}

func referencesObject(obj client.Object, annotationKey, objID string) bool {
	if !util.ContainsFinalizer(obj, core.TemplatingFinalizer) {
		return false
	}

	annotationValue, ok := obj.GetAnnotations()[annotationKey]
	if !ok {
		return false
	}

	values := make([]string, 0)
	if err := json.Unmarshal([]byte(annotationValue), &values); err != nil {
		return false
	}

	return sets.New(values...).Has(objID)
}

func releaseFromSource(ctx context.Context, source client.Object) error {
	totalReference, updated, err := updateAnnotation(ctx, source, true)
	if err != nil {
		return err
	}
	if !updated {
		return nil
	}

	updateFinalizer(ctx, source, totalReference == 0)

	return k8s.Update(ctx, source)
}
