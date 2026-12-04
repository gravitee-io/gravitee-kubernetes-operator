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

package lifecycle_test

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-logr/logr"
	"github.com/go-logr/logr/funcr"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/group"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/apim"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/hash"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/lifecycle"
)

const (
	testNs        = "default"
	testFinalizer = "finalizers.gravitee.io/lifecycle-test"
)

type upsertResponse struct{ ID string }

func (upsertResponse) GetOrgID() string { return "" }
func (upsertResponse) GetEnvID() string { return "" }

type groupLifecycle = lifecycle.ResourceLifecycle[*v1alpha1.Group, testDTO, *testClient, upsertResponse]

// remote records what the lifecycle sent to the fake remote API.
type remote struct {
	upserted  []testDTO
	deleted   []testDTO
	upsertErr error
	deleteErr error
}

func newGroupLifecycle(r *remote) groupLifecycle {
	return groupLifecycle{
		Finalizer:     testFinalizer,
		ResolveRefs:   noopRefs,
		ClientFactory: resolveCtx(&testClient{}),
		ToDTO:         toDTO,
		Upsert: func(_ context.Context, _ *testClient, dto testDTO) (upsertResponse, error) {
			r.upserted = append(r.upserted, dto)
			return upsertResponse{ID: "remote-id"}, r.upsertErr
		},
		Delete: func(_ context.Context, _ *testClient, dto testDTO) error {
			r.deleted = append(r.deleted, dto)
			return r.deleteErr
		},
	}
}

func newCluster(objects ...client.Object) client.Client {
	scheme := runtime.NewScheme()
	Expect(clientgoscheme.AddToScheme(scheme)).To(Succeed())
	Expect(v1alpha1.AddToScheme(scheme)).To(Succeed())
	cli := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(objects...).
		WithStatusSubresource(&v1alpha1.Group{}).
		Build()
	k8s.RegisterClient(cli)
	return cli
}

func deletingGroup(name string, finalizers ...string) *v1alpha1.Group {
	g := newGroup(name, testNs)
	g.Finalizers = finalizers
	g.DeletionTimestamp = &metav1.Time{Time: time.Now()}
	return g
}

func reconcile(l groupLifecycle, cli client.Client, name string) (ctrl.Result, error) {
	req := ctrl.Request{NamespacedName: types.NamespacedName{Namespace: testNs, Name: name}}
	return l.Reconcile(context.Background(), cli, record.NewFakeRecorder(20), req, &v1alpha1.Group{})
}

// reconcileLogged reconciles name and returns what was logged on the way.
func reconcileLogged(l groupLifecycle, cli client.Client, name string) ([]string, error) {
	var lines []string
	logger := funcr.New(func(prefix, args string) { lines = append(lines, args) }, funcr.Options{})
	req := ctrl.Request{NamespacedName: types.NamespacedName{Namespace: testNs, Name: name}}
	_, err := l.Reconcile(logr.NewContext(context.Background(), logger), cli, record.NewFakeRecorder(20), req,
		&v1alpha1.Group{})
	return lines, err
}

// expectReleaseWarning asserts that a delete released without reaching the platform logged why.
func expectReleaseWarning(lines []string) {
	GinkgoHelper()
	Expect(lines).To(ContainElement(And(
		ContainSubstring("Releasing the finalizer without deleting the resource from the platform"),
		ContainSubstring(`"severity"="warning"`),
		ContainSubstring(`secrets \"token\" not found`),
	)))
}

func fetch(cli client.Client, name string) *v1alpha1.Group {
	g := &v1alpha1.Group{}
	Expect(cli.Get(context.Background(), types.NamespacedName{Namespace: testNs, Name: name}, g)).To(Succeed())
	return g
}

func condition(g *v1alpha1.Group, conditionType string) metav1.Condition {
	c, ok := g.GetConditions()[conditionType]
	Expect(ok).To(BeTrue(), "missing condition %s", conditionType)
	return c
}

func reconcileErrorType(err error) gerrors.ErrorType {
	var re gerrors.ReconcileError
	Expect(errors.As(err, &re)).To(BeTrue(), "not a ReconcileError: %v", err)
	return re.Type
}

var _ = Describe("ResourceLifecycle.Reconcile", func() {
	var r *remote

	BeforeEach(func() {
		r = &remote{}
	})

	Describe("create or update", func() {
		It("adds the finalizer and spec hash, upserts the DTO and reports success", func() {
			cli := newCluster(newGroup("g1", testNs))

			result, err := reconcile(newGroupLifecycle(r), cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal(ctrl.Result{}))
			Expect(r.upserted).To(ConsistOf(testDTO{Key: "g1", Name: "g1"}))

			g := fetch(cli, "g1")
			Expect(g.Finalizers).To(ContainElement(testFinalizer))
			Expect(g.Annotations).To(HaveKeyWithValue(core.LastSpecHashAnnotation, hash.Calculate(g.GetSpec())))
			Expect(condition(g, k8s.ConditionAccepted).Status).To(Equal(metav1.ConditionTrue))
			Expect(condition(g, k8s.ConditionResolvedRefs).Status).To(Equal(metav1.ConditionTrue))
		})

		It("persists status set by PostUpsert", func() {
			cli := newCluster(newGroup("g1", testNs))
			l := newGroupLifecycle(r)
			l.PostUpsert = func(_ context.Context, g *v1alpha1.Group, resp upsertResponse) error {
				g.Status.ID = resp.ID
				return nil
			}

			_, err := reconcile(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(fetch(cli, "g1").Status.ID).To(Equal("remote-id"))
		})

		It("does not wrap a PostUpsert error as a control plane error", func() {
			cli := newCluster(newGroup("g1", testNs))
			l := newGroupLifecycle(r)
			l.PostUpsert = func(context.Context, *v1alpha1.Group, upsertResponse) error {
				return errors.New("post upsert failed")
			}

			_, err := reconcile(l, cli, "g1")

			Expect(err).To(MatchError("post upsert failed"))
			accepted := condition(fetch(cli, "g1"), k8s.ConditionAccepted)
			Expect(accepted.Status).To(Equal(metav1.ConditionFalse))
			Expect(accepted.Reason).To(Equal("ReconcileFailed"))
		})
	})

	upsertErrorEntries := []TableEntry{
		Entry("plain error is wrapped as a recoverable control plane error",
			errors.New("boom"), gerrors.ControlPlaneError, true),
		Entry("recoverable server error requeues",
			gerrors.ServerError{StatusCode: 503}, gerrors.ControlPlaneError, true),
		Entry("unrecoverable server error aborts",
			gerrors.ServerError{StatusCode: 400}, gerrors.ControlPlaneError, false),
		Entry("a ReconcileError passes through unchanged",
			gerrors.NewIllegalStateError(errors.New("bad state")), gerrors.IllegalStateError, false),
	}

	DescribeTable("classifies Upsert errors",
		func(upsertErr error, wantType gerrors.ErrorType, wantRequeue bool) {
			cli := newCluster(newGroup("g1", testNs))
			r.upsertErr = upsertErr

			_, err := reconcile(newGroupLifecycle(r), cli, "g1")

			if wantRequeue {
				Expect(reconcileErrorType(err)).To(Equal(wantType))
			} else {
				Expect(err).ToNot(HaveOccurred())
			}
			accepted := condition(fetch(cli, "g1"), k8s.ConditionAccepted)
			Expect(accepted.Status).To(Equal(metav1.ConditionFalse))
			Expect(accepted.Reason).To(Equal(string(wantType)))
		},
		upsertErrorEntries,
	)

	Describe("OnUpsertError", func() {
		DescribeTable("passes a failed Upsert's error to OnUpsertError, persists its status, and keeps the classification",
			func(upsertErr error, wantType gerrors.ErrorType, wantRequeue bool) {
				cli := newCluster(newGroup("g1", testNs))
				r.upsertErr = upsertErr
				l := newGroupLifecycle(r)
				var received error
				l.OnUpsertError = func(_ context.Context, g *v1alpha1.Group, err error) error {
					received = err
					g.Status.ID = "refused"
					return nil
				}
				postUpsert := false
				l.PostUpsert = func(context.Context, *v1alpha1.Group, upsertResponse) error {
					postUpsert = true
					return nil
				}

				_, err := reconcile(l, cli, "g1")

				Expect(received).To(MatchError(upsertErr))
				Expect(postUpsert).To(BeFalse())
				if wantRequeue {
					Expect(reconcileErrorType(err)).To(Equal(wantType))
				} else {
					Expect(err).ToNot(HaveOccurred())
				}
				stored := fetch(cli, "g1")
				Expect(stored.Status.ID).To(Equal("refused"))
				Expect(condition(stored, k8s.ConditionAccepted).Reason).To(Equal(string(wantType)))
			},
			upsertErrorEntries,
		)

		It("returns the error OnUpsertError returns, as-is", func() {
			cli := newCluster(newGroup("g1", testNs))
			r.upsertErr = gerrors.ServerError{StatusCode: 400}
			l := newGroupLifecycle(r)
			l.OnUpsertError = func(_ context.Context, g *v1alpha1.Group, err error) error {
				g.Status.ID = "refused"
				return fmt.Errorf("refused: %w", err)
			}

			_, err := reconcile(l, cli, "g1")

			Expect(err).To(MatchError("refused: " + gerrors.ServerError{StatusCode: 400}.Error()))
			Expect(errors.As(err, new(gerrors.ReconcileError))).To(BeFalse())
			Expect(errors.As(err, new(gerrors.ServerError))).To(BeTrue())
			stored := fetch(cli, "g1")
			Expect(stored.Status.ID).To(Equal("refused"))
			Expect(condition(stored, k8s.ConditionAccepted).Status).To(Equal(metav1.ConditionFalse))
		})

		It("does not call OnUpsertError when Upsert succeeds", func() {
			cli := newCluster(newGroup("g1", testNs))
			l := newGroupLifecycle(r)
			called := false
			l.OnUpsertError = func(context.Context, *v1alpha1.Group, error) error {
				called = true
				return nil
			}

			_, err := reconcile(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(called).To(BeFalse())
		})
	})

	Describe("delete", func() {
		It("deletes the remote DTO and removes the finalizer", func() {
			cli := newCluster(deletingGroup("g1", testFinalizer))

			_, err := reconcile(newGroupLifecycle(r), cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(r.deleted).To(ConsistOf(testDTO{Key: "g1", Name: "g1"}))
			err = cli.Get(context.Background(), types.NamespacedName{Namespace: testNs, Name: "g1"}, &v1alpha1.Group{})
			Expect(apierrors.IsNotFound(err)).To(BeTrue())
		})

		It("keeps the finalizer and skips Delete when DeleteGuard refuses", func() {
			cli := newCluster(deletingGroup("g1", testFinalizer))
			l := newGroupLifecycle(r)
			l.DeleteGuard = func(context.Context, *v1alpha1.Group) error {
				return errors.New("still referenced")
			}

			_, err := reconcile(l, cli, "g1")

			Expect(err).To(MatchError("still referenced"))
			Expect(r.deleted).To(BeEmpty())
			g := fetch(cli, "g1")
			Expect(g.Finalizers).To(ContainElement(testFinalizer))
			Expect(condition(g, k8s.ConditionAccepted).Message).To(ContainSubstring("still referenced"))
		})

		It("requeues a delete the remote refused with a 400, keeping the finalizer", func() {
			cli := newCluster(deletingGroup("g1", testFinalizer))
			l := newGroupLifecycle(r)
			r.deleteErr = gerrors.ServerError{StatusCode: 400, Message: "in use"}

			_, err := reconcile(l, cli, "g1")

			Expect(reconcileErrorType(err)).To(Equal(gerrors.ControlPlaneError))
			g := fetch(cli, "g1")
			Expect(g.Finalizers).To(ContainElement(testFinalizer))
			accepted := condition(g, k8s.ConditionAccepted)
			Expect(accepted.Reason).To(Equal(string(gerrors.ControlPlaneError)))
			Expect(accepted.Message).To(ContainSubstring("in use"))

			r.deleteErr = nil
			_, err = reconcile(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			err = cli.Get(context.Background(), types.NamespacedName{Namespace: testNs, Name: "g1"}, &v1alpha1.Group{})
			Expect(apierrors.IsNotFound(err)).To(BeTrue())
		})
	})

	Describe("PostDelete", func() {
		// postDelete records the remote deletes already made each time PostDelete runs.
		postDelete := func(l *groupLifecycle, deletesSeen *[]int, err *error) {
			l.PostDelete = func(_ context.Context, g *v1alpha1.Group) error {
				Expect(g.Name).To(Equal("g1"))
				*deletesSeen = append(*deletesSeen, len(r.deleted))
				return *err
			}
		}

		It("runs after Delete, then releases the finalizer", func() {
			cli := newCluster(deletingGroup("g1", testFinalizer))
			l := newGroupLifecycle(r)
			var deletesSeen []int
			var postDeleteErr error
			postDelete(&l, &deletesSeen, &postDeleteErr)

			_, err := reconcile(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(deletesSeen).To(Equal([]int{1}))
			err = cli.Get(context.Background(), types.NamespacedName{Namespace: testNs, Name: "g1"}, &v1alpha1.Group{})
			Expect(apierrors.IsNotFound(err)).To(BeTrue())
		})

		It("runs when a reference is already gone, without Delete", func() {
			cli := newCluster(deletingGroup("g1", testFinalizer))
			l := newGroupLifecycle(r)
			l.ResolveRefs = func(context.Context, *v1alpha1.Group, string) error {
				return apierrors.NewNotFound(corev1.Resource("secrets"), "token")
			}
			var deletesSeen []int
			var postDeleteErr error
			postDelete(&l, &deletesSeen, &postDeleteErr)

			_, err := reconcile(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(deletesSeen).To(Equal([]int{0}))
			err = cli.Get(context.Background(), types.NamespacedName{Namespace: testNs, Name: "g1"}, &v1alpha1.Group{})
			Expect(apierrors.IsNotFound(err)).To(BeTrue())
		})

		It("runs when the client factory reads a reference already gone, without Delete", func() {
			cli := newCluster(deletingGroup("g1", testFinalizer))
			l := newGroupLifecycle(r)
			l.ClientFactory = func(context.Context, *v1alpha1.Group) (*testClient, error) {
				return nil, apierrors.NewNotFound(corev1.Resource("secrets"), "token")
			}
			var deletesSeen []int
			var postDeleteErr error
			postDelete(&l, &deletesSeen, &postDeleteErr)

			_, err := reconcile(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(deletesSeen).To(Equal([]int{0}))
			err = cli.Get(context.Background(), types.NamespacedName{Namespace: testNs, Name: "g1"}, &v1alpha1.Group{})
			Expect(apierrors.IsNotFound(err)).To(BeTrue())
		})

		It("keeps the finalizer when it fails, and releases it once a retry succeeds", func() {
			cli := newCluster(deletingGroup("g1", testFinalizer))
			l := newGroupLifecycle(r)
			var deletesSeen []int
			postDeleteErr := errors.New("cannot recount")
			postDelete(&l, &deletesSeen, &postDeleteErr)

			_, err := reconcile(l, cli, "g1")

			Expect(err).To(MatchError("cannot recount"))
			Expect(fetch(cli, "g1").Finalizers).To(ContainElement(testFinalizer))

			postDeleteErr = nil
			_, err = reconcile(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(deletesSeen).To(Equal([]int{1, 2}))
			err = cli.Get(context.Background(), types.NamespacedName{Namespace: testNs, Name: "g1"}, &v1alpha1.Group{})
			Expect(apierrors.IsNotFound(err)).To(BeTrue())
		})
	})

	It("does not delete when its finalizer is already gone", func() {
		cli := newCluster(deletingGroup("g1", "other/finalizer"))

		_, err := reconcile(newGroupLifecycle(r), cli, "g1")

		Expect(err).ToNot(HaveOccurred())
		Expect(r.deleted).To(BeEmpty())
	})

	Describe("delete with a reference already gone", func() {
		It("releases the finalizer without calling Delete", func() {
			cli := newCluster(deletingGroup("g1", testFinalizer))
			l := newGroupLifecycle(r)
			l.ResolveRefs = func(context.Context, *v1alpha1.Group, string) error {
				notFound := apierrors.NewNotFound(corev1.Resource("secrets"), "token")
				return fmt.Errorf("resolve secret: %w", notFound)
			}

			lines, err := reconcileLogged(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(r.deleted).To(BeEmpty())
			err = cli.Get(context.Background(), types.NamespacedName{Namespace: testNs, Name: "g1"}, &v1alpha1.Group{})
			Expect(apierrors.IsNotFound(err)).To(BeTrue())
			expectReleaseWarning(lines)
		})

		It("releases the finalizer of a resource that never had a contextRef", func() {
			g := deletingGroup("g1", testFinalizer)
			g.Spec.Context = nil
			cli := newCluster(g)
			l := newGroupLifecycle(r)
			l.ResolveRefs = apim.ResolveContextRef[*v1alpha1.Group]

			lines, err := reconcileLogged(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(r.deleted).To(BeEmpty())
			err = cli.Get(context.Background(), types.NamespacedName{Namespace: testNs, Name: "g1"}, &v1alpha1.Group{})
			Expect(apierrors.IsNotFound(err)).To(BeTrue())
			Expect(lines).To(ContainElement(And(
				ContainSubstring("Releasing the finalizer without deleting the resource from the platform"),
				ContainSubstring("spec.contextRef) is required"),
			)))
		})

		It("still requeues on any other resolution error", func() {
			cli := newCluster(deletingGroup("g1", testFinalizer))
			l := newGroupLifecycle(r)
			l.ResolveRefs = func(context.Context, *v1alpha1.Group, string) error {
				return errors.New("api server unavailable")
			}

			_, err := reconcile(l, cli, "g1")

			Expect(reconcileErrorType(err)).To(Equal(gerrors.ResolveRefError))
			Expect(r.deleted).To(BeEmpty())
			Expect(fetch(cli, "g1").Finalizers).To(ContainElement(testFinalizer))
		})
	})

	It("fails, without upserting or retrying, when ToDTO cannot map the resource", func() {
		cli := newCluster(newGroup("g1", testNs))
		l := newGroupLifecycle(r)
		l.ToDTO = failToDTO

		_, err := reconcile(l, cli, "g1")

		Expect(err).ToNot(HaveOccurred())
		Expect(r.upserted).To(BeEmpty())
		accepted := condition(fetch(cli, "g1"), k8s.ConditionAccepted)
		Expect(accepted.Status).To(Equal(metav1.ConditionFalse))
		Expect(accepted.Message).To(ContainSubstring("cannot map"))
	})

	Describe("client factory failure", func() {
		It("requeues a create with a ResolveRef error and does not upsert", func() {
			cli := newCluster(newGroup("g1", testNs))
			l := newGroupLifecycle(r)
			l.ClientFactory = failResolveCtx("context not found")

			_, err := reconcile(l, cli, "g1")

			Expect(reconcileErrorType(err)).To(Equal(gerrors.ResolveRefError))
			Expect(r.upserted).To(BeEmpty())
			refs := condition(fetch(cli, "g1"), k8s.ConditionResolvedRefs)
			Expect(refs.Status).To(Equal(metav1.ConditionFalse))
			Expect(refs.Message).To(ContainSubstring("context not found"))
		})

		It("requeues a delete, keeping the finalizer and skipping Delete", func() {
			cli := newCluster(deletingGroup("g1", testFinalizer))
			l := newGroupLifecycle(r)
			l.ClientFactory = failResolveCtx("context not found")

			_, err := reconcile(l, cli, "g1")

			Expect(reconcileErrorType(err)).To(Equal(gerrors.ResolveRefError))
			Expect(r.deleted).To(BeEmpty())
			Expect(fetch(cli, "g1").Finalizers).To(ContainElement(testFinalizer))
		})

		// The context resolves, but its Secret was deleted first, in a namespace teardown for instance.
		It("releases the finalizer of a delete without calling Delete when what it reads is gone", func() {
			cli := newCluster(deletingGroup("g1", testFinalizer))
			l := newGroupLifecycle(r)
			l.ClientFactory = func(context.Context, *v1alpha1.Group) (*testClient, error) {
				notFound := apierrors.NewNotFound(corev1.Resource("secrets"), "token")
				return nil, fmt.Errorf("resolve secret: %w", notFound)
			}

			lines, err := reconcileLogged(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(r.deleted).To(BeEmpty())
			err = cli.Get(context.Background(), types.NamespacedName{Namespace: testNs, Name: "g1"}, &v1alpha1.Group{})
			Expect(apierrors.IsNotFound(err)).To(BeTrue())
			expectReleaseWarning(lines)
		})

		// The error wraps a NotFound: only the class tells a mapping error from a missing reference.
		It("still requeues a delete when ToDTO cannot map the resource", func() {
			cli := newCluster(deletingGroup("g1", testFinalizer))
			l := newGroupLifecycle(r)
			l.ToDTO = func(*v1alpha1.Group) (testDTO, error) {
				notFound := apierrors.NewNotFound(corev1.Resource("secrets"), "token")
				return testDTO{}, fmt.Errorf("map members: %w", notFound)
			}

			_, err := reconcile(l, cli, "g1")

			Expect(reconcileErrorType(err)).To(Equal(gerrors.IllegalStateError))
			Expect(r.deleted).To(BeEmpty())
			Expect(fetch(cli, "g1").Finalizers).To(ContainElement(testFinalizer))
		})
	})

	Describe("Owner", func() {
		// parentGroup is an owner as read through the typed client: no TypeMeta.
		parentGroup := func() *v1alpha1.Group {
			parent := newGroup("parent", testNs)
			parent.TypeMeta = metav1.TypeMeta{}
			parent.UID = "parent-uid"
			return parent
		}
		ownerNamed := func(g *v1alpha1.Group, name string) metav1.OwnerReference {
			for _, ref := range g.OwnerReferences {
				if ref.Name == name {
					return ref
				}
			}
			Fail("no ownerReference named " + name)
			return metav1.OwnerReference{}
		}

		It("adds a plain ownerReference resolved from the scheme, keeping the existing ones", func() {
			parent := parentGroup()
			g1 := newGroup("g1", testNs)
			other := metav1.OwnerReference{APIVersion: "v1", Kind: "ConfigMap", Name: "other", UID: "other-uid"}
			g1.OwnerReferences = []metav1.OwnerReference{other}
			cli := newCluster(g1, parent)
			l := newGroupLifecycle(r)
			l.Owner = func(context.Context, *v1alpha1.Group) (client.Object, bool, error) { return parent, false, nil }

			_, err := reconcile(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			stored := fetch(cli, "g1")
			Expect(stored.OwnerReferences).To(HaveLen(2))
			Expect(ownerNamed(stored, "other")).To(Equal(other))
			owner := ownerNamed(stored, "parent")
			Expect(owner.APIVersion).To(Equal("gravitee.io/v1alpha1"))
			Expect(owner.Kind).To(Equal("Group"))
			Expect(owner.UID).To(Equal(types.UID("parent-uid")))
			Expect(owner.Controller).To(BeNil())
			Expect(owner.BlockOwnerDeletion == nil || !*owner.BlockOwnerDeletion).To(BeTrue())
		})

		It("does not duplicate the ownerReference on a second reconcile", func() {
			parent := parentGroup()
			cli := newCluster(newGroup("g1", testNs), parent)
			l := newGroupLifecycle(r)
			l.Owner = func(context.Context, *v1alpha1.Group) (client.Object, bool, error) { return parent, false, nil }

			_, err := reconcile(l, cli, "g1")
			Expect(err).ToNot(HaveOccurred())
			_, err = reconcile(l, cli, "g1")
			Expect(err).ToNot(HaveOccurred())

			Expect(fetch(cli, "g1").OwnerReferences).To(HaveLen(1))
		})

		It("saves no ownerReference, and does not fail, when Owner cannot find the owner", func() {
			notFound := apierrors.NewNotFound(v1alpha1.GroupVersion.WithResource("groups").GroupResource(), "parent")
			cli := newCluster(newGroup("g1", testNs))
			l := newGroupLifecycle(r)
			l.Owner = func(context.Context, *v1alpha1.Group) (client.Object, bool, error) { return nil, false, notFound }
			l.ResolveRefs = func(context.Context, *v1alpha1.Group, string) error { return notFound }

			_, err := reconcile(l, cli, "g1")

			Expect(reconcileErrorType(err)).To(Equal(gerrors.ResolveRefError))
			Expect(r.upserted).To(BeEmpty())
			stored := fetch(cli, "g1")
			Expect(stored.OwnerReferences).To(BeEmpty())
			Expect(stored.Finalizers).To(ContainElement(testFinalizer))
		})

		It("upserts without an ownerReference when only Owner fails", func() {
			cli := newCluster(newGroup("g1", testNs))
			l := newGroupLifecycle(r)
			l.Owner = func(context.Context, *v1alpha1.Group) (client.Object, bool, error) {
				return nil, false, errors.New("cache not synced")
			}

			_, err := reconcile(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(r.upserted).To(HaveLen(1))
			stored := fetch(cli, "g1")
			Expect(stored.OwnerReferences).To(BeEmpty())
			Expect(condition(stored, k8s.ConditionAccepted).Status).To(Equal(metav1.ConditionTrue))
		})

		DescribeTable("saves the ownerReference and the finalizer, but not the spec hash, when the reconcile fails",
			func(fail func(l *groupLifecycle)) {
				parent := parentGroup()
				cli := newCluster(newGroup("g1", testNs), parent)
				l := newGroupLifecycle(r)
				l.Owner = func(context.Context, *v1alpha1.Group) (client.Object, bool, error) { return parent, false, nil }
				fail(&l)

				_, _ = reconcile(l, cli, "g1")

				stored := fetch(cli, "g1")
				Expect(ownerNamed(stored, "parent").UID).To(Equal(types.UID("parent-uid")))
				Expect(stored.Finalizers).To(ContainElement(testFinalizer))
				Expect(stored.Annotations).ToNot(HaveKey(core.LastSpecHashAnnotation))
			},
			Entry("saves the ownerReference when the upsert fails", func(*groupLifecycle) {
				r.upsertErr = gerrors.ServerError{StatusCode: 400}
			}),
			Entry("saves the ownerReference when ResolveRefs fails", func(l *groupLifecycle) {
				l.ResolveRefs = func(context.Context, *v1alpha1.Group, string) error { return errors.New("secret missing") }
			}),
		)

		It("saves the finalizer and the ownerReference in one Update", func() {
			parent := parentGroup()
			fakeCli, ok := newCluster(newGroup("g1", testNs), parent).(client.WithWatch)
			Expect(ok).To(BeTrue())
			updates := 0
			cli := interceptor.NewClient(fakeCli, interceptor.Funcs{
				Update: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
					updates++
					return c.Update(ctx, obj, opts...)
				},
			})
			updatesBeforeUpsert := -1
			l := newGroupLifecycle(r)
			l.Owner = func(context.Context, *v1alpha1.Group) (client.Object, bool, error) { return parent, false, nil }
			var savedBeforeUpsert *v1alpha1.Group
			l.Upsert = func(context.Context, *testClient, testDTO) (upsertResponse, error) {
				updatesBeforeUpsert = updates
				savedBeforeUpsert = fetch(cli, "g1")
				return upsertResponse{}, nil
			}

			_, err := reconcile(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(updatesBeforeUpsert).To(Equal(1))
			Expect(savedBeforeUpsert.Finalizers).To(ContainElement(testFinalizer))
			Expect(ownerNamed(savedBeforeUpsert, "parent").UID).To(Equal(types.UID("parent-uid")))
		})

		It("makes no metadata Update once the finalizer and the ownerReference are saved", func() {
			parent := parentGroup()
			fakeCli, ok := newCluster(newGroup("g1", testNs), parent).(client.WithWatch)
			Expect(ok).To(BeTrue())
			updates := 0
			cli := interceptor.NewClient(fakeCli, interceptor.Funcs{
				Update: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
					updates++
					return c.Update(ctx, obj, opts...)
				},
			})
			l := newGroupLifecycle(r)
			l.Owner = func(context.Context, *v1alpha1.Group) (client.Object, bool, error) { return parent, false, nil }
			_, err := reconcile(l, cli, "g1")
			Expect(err).ToNot(HaveOccurred())

			updates = 0
			updatesBeforeUpsert := -1
			l.Upsert = func(context.Context, *testClient, testDTO) (upsertResponse, error) {
				updatesBeforeUpsert = updates
				return upsertResponse{}, nil
			}
			_, err = reconcile(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(updatesBeforeUpsert).To(Equal(0))
		})

		It("writes the failure status and retries, without upserting, when the metadata save is refused", func() {
			fakeCli, ok := newCluster(newGroup("g1", testNs)).(client.WithWatch)
			Expect(ok).To(BeTrue())
			refused := apierrors.NewForbidden(schema.GroupResource{Group: "gravitee.io", Resource: "groups"}, "g1",
				errors.New("admission webhook denied the request"))
			cli := interceptor.NewClient(fakeCli, interceptor.Funcs{
				Update: func(context.Context, client.WithWatch, client.Object, ...client.UpdateOption) error {
					return refused
				},
			})

			_, err := reconcile(newGroupLifecycle(r), cli, "g1")

			Expect(err).To(MatchError(refused))
			Expect(r.upserted).To(BeEmpty())
			saved := fetch(cli, "g1")
			Expect(saved.Finalizers).To(BeEmpty())
			accepted := condition(saved, k8s.ConditionAccepted)
			Expect(accepted.Status).To(Equal(metav1.ConditionFalse))
			Expect(accepted.Message).To(ContainSubstring("admission webhook denied the request"))
		})

		It("sets no ownerReference when Owner returns nil", func() {
			cli := newCluster(newGroup("g1", testNs))
			l := newGroupLifecycle(r)
			l.Owner = func(context.Context, *v1alpha1.Group) (client.Object, bool, error) { return nil, false, nil }

			_, err := reconcile(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(fetch(cli, "g1").OwnerReferences).To(BeEmpty())
			Expect(r.upserted).To(HaveLen(1))
		})
	})

	Describe("ResolveRefs", func() {
		It("sets no ResolvedRefs condition on success when ResolveRefs is nil", func() {
			cli := newCluster(newGroup("g1", testNs))
			l := newGroupLifecycle(r)
			l.ResolveRefs = nil

			_, err := reconcile(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(r.upserted).To(HaveLen(1))
			g := fetch(cli, "g1")
			Expect(condition(g, k8s.ConditionAccepted).Status).To(Equal(metav1.ConditionTrue))
			Expect(g.GetConditions()).ToNot(HaveKey(k8s.ConditionResolvedRefs))
		})

		It("sets no ResolvedRefs condition on failure when ResolveRefs is nil", func() {
			cli := newCluster(newGroup("g1", testNs))
			l := newGroupLifecycle(r)
			l.ResolveRefs = nil
			r.upsertErr = errors.New("boom")

			_, err := reconcile(l, cli, "g1")

			Expect(err).To(HaveOccurred())
			g := fetch(cli, "g1")
			Expect(condition(g, k8s.ConditionAccepted).Status).To(Equal(metav1.ConditionFalse))
			Expect(g.GetConditions()).ToNot(HaveKey(k8s.ConditionResolvedRefs))
		})

		It("reports a client factory failure on Accepted when ResolveRefs is nil", func() {
			cli := newCluster(newGroup("g1", testNs))
			l := newGroupLifecycle(r)
			l.ResolveRefs = nil
			l.ClientFactory = failResolveCtx("context not found")

			_, err := reconcile(l, cli, "g1")

			Expect(err).To(HaveOccurred())
			g := fetch(cli, "g1")
			Expect(g.GetConditions()).ToNot(HaveKey(k8s.ConditionResolvedRefs))
			accepted := condition(g, k8s.ConditionAccepted)
			Expect(accepted.Status).To(Equal(metav1.ConditionFalse))
			Expect(accepted.Message).To(ContainSubstring("context not found"))
		})

		It("keeps a ResolvedRefs=False that ResolveRefs reports without failing, and still upserts", func() {
			cli := newCluster(newGroup("g1", testNs))
			l := newGroupLifecycle(r)
			l.ResolveRefs = func(_ context.Context, g *v1alpha1.Group, _ string) error {
				k8s.SetCondition(g, k8s.NewResolvedRefsConditionBuilder(g.GetGeneration()).
					RejectGroupNotFound("group [devs] not found").Build())
				return nil
			}

			_, err := reconcile(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(r.upserted).To(HaveLen(1))
			g := fetch(cli, "g1")
			Expect(condition(g, k8s.ConditionAccepted).Status).To(Equal(metav1.ConditionTrue))
			refs := condition(g, k8s.ConditionResolvedRefs)
			Expect(refs.Status).To(Equal(metav1.ConditionFalse))
			Expect(refs.Message).To(ContainSubstring("group [devs] not found"))
		})

		It("fails with a ResolveRef error and does not upsert", func() {
			cli := newCluster(newGroup("g1", testNs))
			l := newGroupLifecycle(r)
			l.ResolveRefs = func(context.Context, *v1alpha1.Group, string) error {
				return errors.New("secret missing")
			}

			_, err := reconcile(l, cli, "g1")

			Expect(reconcileErrorType(err)).To(Equal(gerrors.ResolveRefError))
			Expect(r.upserted).To(BeEmpty())
			refs := condition(fetch(cli, "g1"), k8s.ConditionResolvedRefs)
			Expect(refs.Status).To(Equal(metav1.ConditionFalse))
			Expect(refs.Message).To(ContainSubstring("secret missing"))
		})

		// With the webhook off, nothing else stops a resource without a contextRef: requeuing it would retry
		// forever.
		It("reports a missing contextRef on Accepted without requeueing or upserting", func() {
			g := newGroup("g1", testNs)
			g.Spec.Context = nil
			cli := newCluster(g)
			l := newGroupLifecycle(r)
			l.ResolveRefs = apim.ResolveContextRef[*v1alpha1.Group]

			result, err := reconcile(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal(ctrl.Result{}))
			Expect(r.upserted).To(BeEmpty())
			accepted := condition(fetch(cli, "g1"), k8s.ConditionAccepted)
			Expect(accepted.Status).To(Equal(metav1.ConditionFalse))
			Expect(accepted.Reason).To(Equal(string(gerrors.IllegalStateError)))
			Expect(accepted.Message).To(ContainSubstring("spec.contextRef) is required"))
		})

		It("reports an IllegalStateError on Accepted without requeueing or upserting", func() {
			cli := newCluster(newGroup("g1", testNs))
			l := newGroupLifecycle(r)
			l.ResolveRefs = func(context.Context, *v1alpha1.Group, string) error {
				return gerrors.NewIllegalStateError(errors.New("ref of another context"))
			}

			result, err := reconcile(l, cli, "g1")

			Expect(err).ToNot(HaveOccurred())
			Expect(result).To(Equal(ctrl.Result{}))
			Expect(r.upserted).To(BeEmpty())
			g := fetch(cli, "g1")
			accepted := condition(g, k8s.ConditionAccepted)
			Expect(accepted.Status).To(Equal(metav1.ConditionFalse))
			Expect(accepted.Message).To(ContainSubstring("ref of another context"))
			// k8s.ErrorToCondition sets ResolvedRefs=False for a ResolveRefError only, as the AuthZ
			// controllers have always reported a ref of another context.
			Expect(condition(g, k8s.ConditionResolvedRefs).Status).To(Equal(metav1.ConditionTrue))
		})
	})

	It("requeues on a template compile error without upserting", func() {
		g := newGroup("g1", testNs)
		g.Spec.Type = &group.Type{Name: "[[ secret `missing/token` ]]"}
		cli := newCluster(g)

		_, err := reconcile(newGroupLifecycle(r), cli, "g1")

		// the Secret may be created later: retry like the other controllers do
		Expect(err).To(HaveOccurred())
		Expect(r.upserted).To(BeEmpty())
		Expect(condition(fetch(cli, "g1"), k8s.ConditionAccepted).Status).To(Equal(metav1.ConditionFalse))
	})
})
