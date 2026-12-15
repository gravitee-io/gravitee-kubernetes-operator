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
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/group"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/refs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	gerrors "github.com/gravitee-io/gravitee-kubernetes-operator/internal/errors"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/lifecycle"
)

// testDTO is the minimal wire payload used across admission tests.
type testDTO struct {
	Key  string
	Name string
}

func (d testDTO) Identity() string { return d.Key }

// testClient stands in for *am.Client or *apim.APIM.
type testClient struct{}

func (c *testClient) Probe(_ context.Context) error { return nil }

func newGroup(name, ns string) *v1alpha1.Group {
	return &v1alpha1.Group{
		TypeMeta: metav1.TypeMeta{Kind: "Group", APIVersion: "gravitee.io/v1alpha1"},
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: ns,
		},
		Spec: v1alpha1.GroupSpec{
			Context: &refs.NamespacedName{Name: "my-ctx", Namespace: ns},
		},
	}
}

// withSpecChange returns a copy of g with another context ref, which toDTO does not map.
func withSpecChange(g *v1alpha1.Group) *v1alpha1.Group {
	changed := g.DeepCopy()
	changed.Spec.Context = &refs.NamespacedName{Name: "other-ctx", Namespace: g.Namespace}
	return changed
}

// synced returns g as the remote accepted it, with an ID.
func synced(g *v1alpha1.Group) *v1alpha1.Group {
	g.Status.ID = g.Name
	return g
}

func toDTO(g *v1alpha1.Group) (testDTO, error) {
	return testDTO{Key: g.Name, Name: g.Name}, nil
}

func failToDTO(*v1alpha1.Group) (testDTO, error) {
	return testDTO{}, fmt.Errorf("cannot map")
}

func resolveCtx(tc *testClient) lifecycle.ClientFactoryFunc[*v1alpha1.Group, *testClient] {
	return func(_ context.Context, _ *v1alpha1.Group) (*testClient, error) {
		return tc, nil
	}
}

func failResolveCtx(msg string) lifecycle.ClientFactoryFunc[*v1alpha1.Group, *testClient] {
	return func(_ context.Context, _ *v1alpha1.Group) (*testClient, error) {
		return nil, fmt.Errorf("%s", msg)
	}
}

func noopRefs(_ context.Context, _ *v1alpha1.Group, _ string) error { return nil }

func minimalAdmission(tc *testClient) lifecycle.AdmissionLifecycle[*v1alpha1.Group, testDTO, *testClient] {
	return lifecycle.AdmissionLifecycle[*v1alpha1.Group, testDTO, *testClient]{
		ResolveRefs:   noopRefs,
		ClientFactory: resolveCtx(tc),
		ToDTO:         toDTO,
	}
}

var _ = Describe("AdmissionLifecycle", func() {

	ctx := context.Background()

	Describe("ValidateCreate", func() {
		It("passes with no optional hooks", func() {
			tc := &testClient{}
			a := minimalAdmission(tc)
			errs := a.ValidateCreate(ctx, newGroup("g1", "ns"))
			Expect(errs.IsSevere()).To(BeFalse())
		})

		It("stops on ResolveContext failure", func() {
			a := lifecycle.AdmissionLifecycle[*v1alpha1.Group, testDTO, *testClient]{
				ResolveRefs:   noopRefs,
				ClientFactory: failResolveCtx("unreachable"),
				ToDTO:         toDTO,
			}
			errs := a.ValidateCreate(ctx, newGroup("g1", "ns"))
			Expect(errs.IsSevere()).To(BeTrue())
			Expect(errs.Severe[0].Message).To(ContainSubstring("unreachable"))
		})

		It("runs PreCheck and stops on severe", func() {
			tc := &testClient{}
			a := minimalAdmission(tc)
			a.PreCheck = func(_ context.Context, _ *v1alpha1.Group) *gerrors.AdmissionErrors {
				e := gerrors.NewAdmissionErrors()
				e.AddSevere("pre-check failed")
				return e
			}
			errs := a.ValidateCreate(ctx, newGroup("g1", "ns"))
			Expect(errs.IsSevere()).To(BeTrue())
			Expect(errs.Severe[0].Message).To(Equal("pre-check failed"))
		})

		It("rejects, without dry-run, a resource ToDTO cannot map", func() {
			tc := &testClient{}
			a := minimalAdmission(tc)
			a.ToDTO = failToDTO
			dryRun := false
			a.DryRun = func(_ context.Context, _ *testClient, _ testDTO) (*gerrors.AdmissionErrors, error) {
				dryRun = true
				return nil, nil
			}
			errs := a.ValidateCreate(ctx, newGroup("g1", "ns"))
			Expect(errs.IsSevere()).To(BeTrue())
			Expect(errs.Severe[0].Message).To(ContainSubstring("cannot map"))
			Expect(dryRun).To(BeFalse())
		})

		It("runs DryRun and reports errors", func() {
			tc := &testClient{}
			a := minimalAdmission(tc)
			a.DryRun = func(_ context.Context, _ *testClient, _ testDTO) (*gerrors.AdmissionErrors, error) {
				e := gerrors.NewAdmissionErrors()
				e.AddSevere("dry run rejected")
				return e, nil
			}
			errs := a.ValidateCreate(ctx, newGroup("g1", "ns"))
			Expect(errs.IsSevere()).To(BeTrue())
			Expect(errs.Severe[0].Message).To(ContainSubstring("dry run rejected"))
		})

		It("rejects with the call error when DryRun fails", func() {
			a := minimalAdmission(&testClient{})
			a.DryRun = func(context.Context, *testClient, testDTO) (*gerrors.AdmissionErrors, error) {
				return nil, errors.New("400: value too short")
			}
			postCheck := false
			a.PostCheck = func(context.Context, *v1alpha1.Group) *gerrors.AdmissionErrors {
				postCheck = true
				return nil
			}

			errs := a.ValidateCreate(ctx, newGroup("g1", "ns"))

			Expect(errs.IsSevere()).To(BeTrue())
			Expect(errs.Severe[0].Message).To(Equal("dry run failed: 400: value too short"))
			Expect(postCheck).To(BeFalse())
		})

		DescribeTable("admits with warnings, and rejects with severe findings",
			func(severe []string, wantSevere bool) {
				a := minimalAdmission(&testClient{})
				a.DryRun = func(context.Context, *testClient, testDTO) (*gerrors.AdmissionErrors, error) {
					e := gerrors.NewAdmissionErrors()
					e.AddWarning("field deprecated")
					for _, message := range severe {
						e.AddSevere(message)
					}
					return e, nil
				}

				errs := a.ValidateCreate(ctx, newGroup("g1", "ns"))

				Expect(errs.IsSevere()).To(Equal(wantSevere))
				Expect(errs.Warning).To(ConsistOf(HaveField("Message", "field deprecated")))
			},
			Entry("warnings only: admitted with the warnings", nil, false),
			Entry("severe and warning: rejected, the warning kept", []string{"name is required"}, true),
		)

		It("reports nothing when DryRun returns no findings and no error", func() {
			a := minimalAdmission(&testClient{})
			a.DryRun = func(context.Context, *testClient, testDTO) (*gerrors.AdmissionErrors, error) {
				return nil, nil
			}

			errs := a.ValidateCreate(ctx, newGroup("g1", "ns"))

			Expect(errs.IsSevere()).To(BeFalse())
			Expect(errs.Warning).To(BeEmpty())
		})

		It("warns and skips DryRun while DeferDryRun gives a reason", func() {
			a := minimalAdmission(&testClient{})
			dryRun := false
			a.DryRun = func(context.Context, *testClient, testDTO) (*gerrors.AdmissionErrors, error) {
				dryRun = true
				return gerrors.NewAdmissionErrors(), nil
			}
			a.DeferDryRun = func(context.Context, *v1alpha1.Group) string { return "server not synced yet" }

			errs := a.ValidateCreate(ctx, newGroup("g1", "ns"))

			Expect(errs.IsSevere()).To(BeFalse())
			Expect(errs.Warning).To(ConsistOf(MatchError("server not synced yet")))
			Expect(dryRun).To(BeFalse())
		})

		It("dry-runs when DeferDryRun gives no reason", func() {
			a := minimalAdmission(&testClient{})
			a.DryRun = func(context.Context, *testClient, testDTO) (*gerrors.AdmissionErrors, error) {
				e := gerrors.NewAdmissionErrors()
				e.AddSevere("refused by the remote")
				return e, nil
			}
			a.DeferDryRun = func(context.Context, *v1alpha1.Group) string { return "" }

			errs := a.ValidateCreate(ctx, newGroup("g1", "ns"))

			Expect(errs.IsSevere()).To(BeTrue())
			Expect(errs.Warning).To(BeEmpty())
		})

		It("runs PostCheck after DryRun", func() {
			tc := &testClient{}
			var order []string
			a := minimalAdmission(tc)
			a.DryRun = func(_ context.Context, _ *testClient, _ testDTO) (*gerrors.AdmissionErrors, error) {
				order = append(order, "dryrun")
				return gerrors.NewAdmissionErrors(), nil
			}
			a.PostCheck = func(_ context.Context, _ *v1alpha1.Group) *gerrors.AdmissionErrors {
				order = append(order, "postcheck")
				return gerrors.NewAdmissionErrors()
			}
			errs := a.ValidateCreate(ctx, newGroup("g1", "ns"))
			Expect(errs.IsSevere()).To(BeFalse())
			Expect(order).To(Equal([]string{"dryrun", "postcheck"}))
		})

		It("collects warnings without rejecting", func() {
			tc := &testClient{}
			a := minimalAdmission(tc)
			a.PreCheck = func(_ context.Context, _ *v1alpha1.Group) *gerrors.AdmissionErrors {
				e := gerrors.NewAdmissionErrors()
				e.AddWarning("heads up")
				return e
			}
			errs := a.ValidateCreate(ctx, newGroup("g1", "ns"))
			Expect(errs.IsSevere()).To(BeFalse())
			Expect(errs.Warning).To(HaveLen(1))
		})
	})

	Describe("ValidateUpdate", func() {
		It("skips validation for an object being deleted", func() {
			a := minimalAdmission(&testClient{})
			a.DryRun = func(context.Context, *testClient, testDTO) (*gerrors.AdmissionErrors, error) {
				e := gerrors.NewAdmissionErrors()
				e.AddSevere("remote already deleted")
				return e, nil
			}
			oldObj := newGroup("g1", "ns")
			newObj := oldObj.DeepCopy()
			newObj.DeletionTimestamp = &metav1.Time{Time: time.Now()}

			errs := a.ValidateUpdate(ctx, oldObj, newObj)

			Expect(errs.IsSevere()).To(BeFalse())
		})

		It("runs ImmutableFields before ResolveRefs, PreCheck and DryRun", func() {
			tc := &testClient{}
			var order []string
			a := minimalAdmission(tc)
			a.ResolveRefs = func(context.Context, *v1alpha1.Group, string) error {
				order = append(order, "refs")
				return nil
			}
			a.PreCheck = func(_ context.Context, _ *v1alpha1.Group) *gerrors.AdmissionErrors {
				order = append(order, "precheck")
				return gerrors.NewAdmissionErrors()
			}
			a.ImmutableFields = func(_, _ *v1alpha1.Group) *gerrors.AdmissionErrors {
				order = append(order, "immutable")
				return gerrors.NewAdmissionErrors()
			}
			a.DryRun = func(_ context.Context, _ *testClient, _ testDTO) (*gerrors.AdmissionErrors, error) {
				order = append(order, "dryrun")
				return gerrors.NewAdmissionErrors(), nil
			}
			oldG := newGroup("g1", "ns")
			errs := a.ValidateUpdate(ctx, oldG, withSpecChange(oldG))
			Expect(errs.IsSevere()).To(BeFalse())
			Expect(order).To(Equal([]string{"immutable", "refs", "precheck", "dryrun"}))
		})

		It("stops on ImmutableFields severe error", func() {
			tc := &testClient{}
			a := minimalAdmission(tc)
			dryRunCalled := false
			a.ImmutableFields = func(_, _ *v1alpha1.Group) *gerrors.AdmissionErrors {
				e := gerrors.NewAdmissionErrors()
				e.AddSevere("field is immutable")
				return e
			}
			a.DryRun = func(_ context.Context, _ *testClient, _ testDTO) (*gerrors.AdmissionErrors, error) {
				dryRunCalled = true
				return gerrors.NewAdmissionErrors(), nil
			}
			errs := a.ValidateUpdate(ctx, newGroup("g1", "ns"), newGroup("g1", "ns"))
			Expect(errs.IsSevere()).To(BeTrue())
			Expect(dryRunCalled).To(BeFalse())
		})
	})

	Describe("ValidateDelete", func() {
		It("passes with no DeleteGuard", func() {
			tc := &testClient{}
			a := minimalAdmission(tc)
			errs := a.ValidateDelete(ctx, newGroup("g1", "ns"))
			Expect(errs.IsSevere()).To(BeFalse())
		})

		It("rejects when DeleteGuard returns an error", func() {
			tc := &testClient{}
			a := minimalAdmission(tc)
			a.DeleteGuard = func(_ context.Context, _ *v1alpha1.Group) error {
				return fmt.Errorf("still referenced")
			}
			errs := a.ValidateDelete(ctx, newGroup("g1", "ns"))
			Expect(errs.IsSevere()).To(BeTrue())
			Expect(errs.Severe[0].Message).To(ContainSubstring("still referenced"))
		})

		It("admits with the warnings DeleteCheck returns", func() {
			a := minimalAdmission(&testClient{})
			a.DeleteCheck = func(context.Context, *v1alpha1.Group) *gerrors.AdmissionErrors {
				e := gerrors.NewAdmissionErrors()
				e.AddWarning("still used by a gateway")
				return e
			}

			errs := a.ValidateDelete(ctx, newGroup("g1", "ns"))

			Expect(errs.IsSevere()).To(BeFalse())
			Expect(errs.Warning).To(ConsistOf(HaveField("Message", "still used by a gateway")))
		})

		It("rejects on a severe DeleteCheck error", func() {
			a := minimalAdmission(&testClient{})
			a.DeleteCheck = func(context.Context, *v1alpha1.Group) *gerrors.AdmissionErrors {
				e := gerrors.NewAdmissionErrors()
				e.AddSevere("cannot delete while in use")
				return e
			}

			errs := a.ValidateDelete(ctx, newGroup("g1", "ns"))

			Expect(errs.IsSevere()).To(BeTrue())
			Expect(errs.Severe[0].Message).To(Equal("cannot delete while in use"))
		})

		It("does not run DeleteCheck once DeleteGuard rejected", func() {
			a := minimalAdmission(&testClient{})
			a.DeleteGuard = func(context.Context, *v1alpha1.Group) error { return errors.New("still referenced") }
			deleteCheck := false
			a.DeleteCheck = func(context.Context, *v1alpha1.Group) *gerrors.AdmissionErrors {
				deleteCheck = true
				return nil
			}

			errs := a.ValidateDelete(ctx, newGroup("g1", "ns"))

			Expect(errs.IsSevere()).To(BeTrue())
			Expect(deleteCheck).To(BeFalse())
		})
	})

	Describe("Pipeline ordering", func() {
		It("executes full create pipeline in order", func() {
			tc := &testClient{}
			var order []string
			a := lifecycle.AdmissionLifecycle[*v1alpha1.Group, testDTO, *testClient]{
				ResolveRefs: func(_ context.Context, _ *v1alpha1.Group, _ string) error {
					order = append(order, "refs")
					return nil
				},
				ClientFactory: func(_ context.Context, _ *v1alpha1.Group) (*testClient, error) {
					order = append(order, "context")
					return tc, nil
				},
				ToDTO: toDTO,
				PreCheck: func(_ context.Context, _ *v1alpha1.Group) *gerrors.AdmissionErrors {
					order = append(order, "precheck")
					return gerrors.NewAdmissionErrors()
				},
				DryRun: func(_ context.Context, _ *testClient, _ testDTO) (*gerrors.AdmissionErrors, error) {
					order = append(order, "dryrun")
					return gerrors.NewAdmissionErrors(), nil
				},
				PostCheck: func(_ context.Context, _ *v1alpha1.Group) *gerrors.AdmissionErrors {
					order = append(order, "postcheck")
					return gerrors.NewAdmissionErrors()
				},
			}
			errs := a.ValidateCreate(ctx, newGroup("g1", "ns"))
			Expect(errs.IsSevere()).To(BeFalse())
			Expect(order).To(Equal([]string{"refs", "context", "precheck", "dryrun", "postcheck"}))
		})

		It("skips DryRun and drift when DryRun callback is nil", func() {
			tc := &testClient{}
			var order []string
			a := lifecycle.AdmissionLifecycle[*v1alpha1.Group, testDTO, *testClient]{
				ResolveRefs:   noopRefs,
				ClientFactory: resolveCtx(tc),
				ToDTO:         toDTO,
				PreCheck: func(_ context.Context, _ *v1alpha1.Group) *gerrors.AdmissionErrors {
					order = append(order, "precheck")
					return gerrors.NewAdmissionErrors()
				},
				PostCheck: func(_ context.Context, _ *v1alpha1.Group) *gerrors.AdmissionErrors {
					order = append(order, "postcheck")
					return gerrors.NewAdmissionErrors()
				},
			}
			errs := a.ValidateCreate(ctx, newGroup("g1", "ns"))
			Expect(errs.IsSevere()).To(BeFalse())
			Expect(order).To(Equal([]string{"precheck", "postcheck"}))
		})
	})
})

var _ = Describe("AdmissionLifecycle drift", func() {
	ctx := context.Background()
	var enabled bool

	BeforeEach(func() {
		enabled = env.Config.DriftDetection.Enabled
		env.Config.DriftDetection.Enabled = true
	})

	AfterEach(func() {
		env.Config.DriftDetection.Enabled = enabled
	})

	withRemote := func(remote testDTO, err error) groupAdmission {
		a := minimalAdmission(&testClient{})
		a.GetRemote = func(context.Context, *testClient, testDTO) (testDTO, error) { return remote, err }
		return a
	}

	It("applies the remote-missing policy when the remote is not found", func() {
		a := withRemote(testDTO{}, gerrors.ServerError{StatusCode: 404})
		g := synced(newGroup("g1", "ns"))

		errs := a.ValidateUpdate(ctx, g, g.DeepCopy())

		Expect(errs.IsSevere()).To(BeTrue())
		Expect(errs.Severe[0].Error()).To(ContainSubstring("not found during drift detection"))
	})

	It("rejects an unchanged CR when the remote changed", func() {
		a := withRemote(testDTO{Key: "g1", Name: "changed remotely"}, nil)
		g := synced(newGroup("g1", "ns"))

		errs := a.ValidateUpdate(ctx, g, g.DeepCopy())

		Expect(errs.IsSevere()).To(BeTrue())
		Expect(errs.Severe[0].Error()).To(ContainSubstring("drift detected"))
	})

	It("compares the DTOs DriftDTO normalises: old, new and remote", func() {
		a := withRemote(testDTO{Key: "g1", Name: "G1"}, nil)
		g := synced(newGroup("g1", "ns"))

		Expect(a.ValidateUpdate(ctx, g, g.DeepCopy()).IsSevere()).To(BeTrue(), "without DriftDTO, g1 != G1")

		var normalised []string
		a.DriftDTO = func(dto testDTO) testDTO {
			normalised = append(normalised, dto.Name)
			dto.Name = strings.ToUpper(dto.Name)
			return dto
		}
		errs := a.ValidateUpdate(ctx, g, g.DeepCopy())

		Expect(errs.IsSevere()).To(BeFalse())
		Expect(normalised).To(ConsistOf("g1", "g1", "G1"))
	})

	It("does not normalise the DTO DryRun sends", func() {
		a := withRemote(testDTO{Key: "g1", Name: "g1"}, nil)
		a.DriftDTO = func(dto testDTO) testDTO {
			dto.Name = strings.ToUpper(dto.Name)
			return dto
		}
		var sent testDTO
		a.DryRun = func(_ context.Context, _ *testClient, dto testDTO) (*gerrors.AdmissionErrors, error) {
			sent = dto
			return gerrors.NewAdmissionErrors(), nil
		}
		g := synced(newGroup("g1", "ns"))

		a.ValidateUpdate(ctx, g, withSpecChange(g))

		Expect(sent.Name).To(Equal("g1"))
	})

	It("accepts when the remote matches", func() {
		a := withRemote(testDTO{Key: "g1", Name: "g1"}, nil)
		g := synced(newGroup("g1", "ns"))

		errs := a.ValidateUpdate(ctx, g, g.DeepCopy())

		Expect(errs.IsSevere()).To(BeFalse())
	})

	It("admits an update holding a template with a warning naming the field", func() {
		templating := env.Config.EnableTemplating
		env.Config.EnableTemplating = true
		DeferCleanup(func() { env.Config.EnableTemplating = templating })
		newCluster(&corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "client", Namespace: "ns"},
			Data:       map[string][]byte{"token": []byte("s3cr3t")},
		})
		a := withRemote(testDTO{Key: "g1", Name: "s3cr3t"}, nil)
		a.ToDTO = func(g *v1alpha1.Group) (testDTO, error) {
			return testDTO{Key: g.Name, Name: g.Spec.Type.Name}, nil
		}
		g := synced(newGroup("g1", "ns"))
		edited := g.DeepCopy()
		edited.Spec.Type = &group.Type{Name: "[[ secret `client/token` ]]"}

		errs := a.ValidateUpdate(ctx, g, edited)

		Expect(errs.IsSevere()).To(BeFalse())
		Expect(errs.Warning).To(ConsistOf(HaveField("Message",
			"spec.name: templating is deprecated. Use a secret provider.")))
	})

	It("never prints a value a secret template resolved to", func() {
		templating := env.Config.EnableTemplating
		env.Config.EnableTemplating = true
		DeferCleanup(func() { env.Config.EnableTemplating = templating })
		newCluster(&corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "client", Namespace: "ns"},
			Data:       map[string][]byte{"token": []byte("s3cr3t")},
		})
		a := withRemote(testDTO{Key: "g1", Name: "changed remotely"}, nil)
		a.ToDTO = func(g *v1alpha1.Group) (testDTO, error) {
			return testDTO{Key: g.Name, Name: g.Spec.Type.Name}, nil
		}
		g := synced(newGroup("g1", "ns"))
		g.Spec.Type = &group.Type{Name: "[[ secret `client/token` ]]"}

		errs := a.ValidateUpdate(ctx, g, g.DeepCopy())

		Expect(errs.Severe).To(ConsistOf(HaveField("Message", And(
			ContainSubstring("drift detected"),
			ContainSubstring("(secret value, not shown)"),
			Not(ContainSubstring("s3cr3t"))))))
	})

	// calls records the PreCheck, DryRun and GetRemote calls of a. Only the tests that set PreCheck record it.
	type calls struct{ preCheck, dryRun, getRemote bool }
	refusingPreCheck := func(a *groupAdmission, c *calls) {
		a.PreCheck = func(context.Context, *v1alpha1.Group) *gerrors.AdmissionErrors {
			c.preCheck = true
			e := gerrors.NewAdmissionErrors()
			e.AddSevere("a check added in a newer GKO refuses this spec")
			return e
		}
	}
	recording := func(a *groupAdmission, c *calls, dryRunErr string) {
		a.DryRun = func(context.Context, *testClient, testDTO) (*gerrors.AdmissionErrors, error) {
			c.dryRun = true
			e := gerrors.NewAdmissionErrors()
			if dryRunErr != "" {
				e.AddSevere(dryRunErr)
			}
			return e, nil
		}
		getRemote := a.GetRemote
		a.GetRemote = func(ctx context.Context, tc *testClient, dto testDTO) (testDTO, error) {
			c.getRemote = true
			return getRemote(ctx, tc, dto)
		}
	}

	It("admits the finalizer save of a resource never synced, without DryRun or GetRemote", func() {
		a := withRemote(testDTO{}, gerrors.ServerError{StatusCode: 404})
		var c calls
		recording(&a, &c, "AM would refuse")
		g := newGroup("g1", "ns")
		withFinalizer := g.DeepCopy()
		withFinalizer.Finalizers = []string{"finalizers.gravitee.io/test"}

		errs := a.ValidateUpdate(ctx, g, withFinalizer)

		Expect(errs.IsSevere()).To(BeFalse())
		Expect(c).To(Equal(calls{}))
	})

	It("admits a finalizer-only update without PreCheck, DryRun or GetRemote, even when PreCheck refuses the spec", func() {
		a := withRemote(testDTO{Key: "g1", Name: "changed remotely"}, nil)
		var c calls
		recording(&a, &c, "APIM would refuse")
		refusingPreCheck(&a, &c)
		g := synced(newGroup("g1", "ns"))
		withFinalizer := g.DeepCopy()
		withFinalizer.Finalizers = []string{"finalizers.gravitee.io/test"}

		errs := a.ValidateUpdate(ctx, g, withFinalizer)

		Expect(errs.IsSevere()).To(BeFalse())
		Expect(c).To(Equal(calls{}))
	})

	It("admits an update that only changes the spec hash without PreCheck, DryRun or GetRemote", func() {
		a := withRemote(testDTO{Key: "g1", Name: "changed remotely"}, nil)
		var c calls
		recording(&a, &c, "APIM would refuse")
		refusingPreCheck(&a, &c)
		g := synced(newGroup("g1", "ns"))
		hashed := g.DeepCopy()
		hashed.Annotations = map[string]string{core.LastSpecHashAnnotation: "new-hash"}

		errs := a.ValidateUpdate(ctx, g, hashed)

		Expect(errs.IsSevere()).To(BeFalse())
		Expect(c).To(Equal(calls{}))
	})

	It("still runs PreCheck on a label change, and refuses it", func() {
		a := withRemote(testDTO{Key: "g1"}, nil)
		var c calls
		recording(&a, &c, "")
		refusingPreCheck(&a, &c)
		g := synced(newGroup("g1", "ns"))
		labelled := g.DeepCopy()
		labelled.Finalizers = []string{"finalizers.gravitee.io/test"}
		labelled.Labels = map[string]string{"team": "a"}

		errs := a.ValidateUpdate(ctx, g, labelled)

		Expect(errs.IsSevere()).To(BeTrue())
		Expect(errs.Severe[0].Error()).To(ContainSubstring("a check added in a newer GKO refuses this spec"))
		Expect(c).To(Equal(calls{preCheck: true}))
	})

	It("dry-runs, without drift, a spec fix of a resource never synced", func() {
		a := withRemote(testDTO{}, gerrors.ServerError{StatusCode: 404})
		var c calls
		recording(&a, &c, "")
		g := newGroup("g1", "ns")

		errs := a.ValidateUpdate(ctx, g, withSpecChange(g))

		Expect(errs.IsSevere()).To(BeFalse())
		Expect(c).To(Equal(calls{dryRun: true}))
	})

	It("runs drift, without DryRun, on a metadata-only update of a synced resource", func() {
		a := withRemote(testDTO{Key: "g1", Name: "changed remotely"}, nil)
		var c calls
		recording(&a, &c, "")
		g := synced(newGroup("g1", "ns"))
		labelled := g.DeepCopy()
		labelled.Labels = map[string]string{"team": "a"}

		errs := a.ValidateUpdate(ctx, g, labelled)

		Expect(errs.IsSevere()).To(BeTrue())
		Expect(errs.Severe[0].Error()).To(ContainSubstring("drift detected"))
		Expect(c).To(Equal(calls{getRemote: true}))
	})

	It("dry-runs a metadata-only update that PayloadChanged reports", func() {
		a := withRemote(testDTO{Key: "g1"}, nil)
		var c calls
		recording(&a, &c, "APIM would refuse")
		a.PayloadChanged = func(oldG, newG *v1alpha1.Group) bool {
			return oldG.Annotations["payload"] != newG.Annotations["payload"]
		}
		g := synced(newGroup("g1", "ns"))
		annotated := g.DeepCopy()
		annotated.Annotations = map[string]string{"payload": "changed"}

		errs := a.ValidateUpdate(ctx, g, annotated)

		Expect(errs.IsSevere()).To(BeTrue())
		Expect(errs.Severe[0].Error()).To(ContainSubstring("APIM would refuse"))
		Expect(c.dryRun).To(BeTrue())
	})

	It("does not dry-run a spec change that PayloadChanged does not report", func() {
		a := withRemote(testDTO{}, gerrors.ServerError{StatusCode: 404})
		var c calls
		recording(&a, &c, "APIM would refuse")
		a.PayloadChanged = func(*v1alpha1.Group, *v1alpha1.Group) bool { return false }
		g := newGroup("g1", "ns")

		errs := a.ValidateUpdate(ctx, g, withSpecChange(g))

		Expect(errs.IsSevere()).To(BeFalse())
		Expect(c).To(Equal(calls{}))
	})

	It("dry-runs and skips drift with the reason DeferDrift gives", func() {
		a := withRemote(testDTO{Key: "g1", Name: "changed remotely"}, nil)
		var c calls
		recording(&a, &c, "")
		var stored *v1alpha1.Group
		a.DeferDrift = func(_ context.Context, oldG, _ *v1alpha1.Group) string {
			stored = oldG
			return "the last apply was refused"
		}
		g := synced(newGroup("g1", "ns"))

		errs := a.ValidateUpdate(ctx, g, withSpecChange(g))

		Expect(errs.IsSevere()).To(BeFalse())
		Expect(errs.Warning).To(ConsistOf(MatchError("the last apply was refused")))
		Expect(c).To(Equal(calls{dryRun: true}))
		Expect(stored).To(BeIdenticalTo(g))
	})

	It("gives DeferDrift the new object with its templates compiled and its refs resolved", func() {
		templating := env.Config.EnableTemplating
		env.Config.EnableTemplating = true
		DeferCleanup(func() { env.Config.EnableTemplating = templating })
		newCluster(&corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "client", Namespace: "ns"},
			Data:       map[string][]byte{"token": []byte("s3cr3t")},
		})
		a := withRemote(testDTO{Key: "g1", Name: "g1"}, nil)
		a.ResolveRefs = func(_ context.Context, g *v1alpha1.Group, _ string) error {
			g.Annotations = map[string]string{"resolved": "true"}
			return nil
		}
		var received *v1alpha1.Group
		a.DeferDrift = func(_ context.Context, _, newG *v1alpha1.Group) string {
			received = newG.DeepCopy()
			return "deferred"
		}
		g := synced(newGroup("g1", "ns"))
		edited := g.DeepCopy()
		edited.Spec.Type = &group.Type{Name: "[[ secret `client/token` ]]"}

		a.ValidateUpdate(ctx, g, edited)

		Expect(received).ToNot(BeNil())
		Expect(received.Spec.Type.Name).To(Equal("s3cr3t"))
		Expect(received.Annotations).To(HaveKeyWithValue("resolved", "true"))
	})

	It("does not call DeferDrift for an object without an ID or with drift detection disabled", func() {
		a := withRemote(testDTO{Key: "g1", Name: "g1"}, nil)
		called := false
		a.DeferDrift = func(context.Context, *v1alpha1.Group, *v1alpha1.Group) string {
			called = true
			return "deferred"
		}
		unsynced := newGroup("g1", "ns")

		errs := a.ValidateUpdate(ctx, unsynced, unsynced.DeepCopy())

		Expect(errs.Warning).To(BeEmpty())
		Expect(called).To(BeFalse())

		env.Config.DriftDetection.Enabled = false
		g := synced(newGroup("g1", "ns"))

		errs = a.ValidateUpdate(ctx, g, g.DeepCopy())

		Expect(errs.Warning).To(BeEmpty())
		Expect(called).To(BeFalse())
	})

	It("compares with the remote when DeferDrift gives no reason", func() {
		a := withRemote(testDTO{Key: "g1", Name: "changed remotely"}, nil)
		var c calls
		recording(&a, &c, "")
		a.DeferDrift = func(context.Context, *v1alpha1.Group, *v1alpha1.Group) string { return "" }
		g := synced(newGroup("g1", "ns"))

		errs := a.ValidateUpdate(ctx, g, g.DeepCopy())

		Expect(errs.IsSevere()).To(BeTrue())
		Expect(errs.Severe[0].Error()).To(ContainSubstring("drift detected"))
		Expect(c).To(Equal(calls{getRemote: true}))
	})

	It("skips drift with a warning when a Secret of the previous version no longer exists", func() {
		templating := env.Config.EnableTemplating
		env.Config.EnableTemplating = true
		DeferCleanup(func() { env.Config.EnableTemplating = templating })
		newCluster()
		a := withRemote(testDTO{Key: "g1", Name: "changed remotely"}, nil)
		g := synced(newGroup("g1", "ns"))
		g.Spec.Type = &group.Type{Name: "[[ secret `deleted/value` ]]"}
		repaired := g.DeepCopy()
		repaired.Spec.Type = &group.Type{Name: "plain"}

		errs := a.ValidateUpdate(ctx, g, repaired)

		Expect(errs.IsSevere()).To(BeFalse())
		Expect(errs.Warning).To(ConsistOf(HaveField("Message",
			ContainSubstring("drift detection skipped, the previous version no longer resolves"))))
	})

	It("skips drift with a warning when a reference of the previous version no longer exists", func() {
		a := withRemote(testDTO{Key: "g1", Name: "changed remotely"}, nil)
		a.ResolveRefs = func(_ context.Context, g *v1alpha1.Group, _ string) error {
			if g.Spec.Type != nil && g.Spec.Type.Name == "old-ref" {
				return gerrors.NewResolveRefError(apierrors.NewNotFound(schema.GroupResource{Resource: "groups"}, "gone"))
			}
			return nil
		}
		g := synced(newGroup("g1", "ns"))
		g.Spec.Type = &group.Type{Name: "old-ref"}
		repaired := g.DeepCopy()
		repaired.Spec.Type = &group.Type{Name: "new-ref"}

		errs := a.ValidateUpdate(ctx, g, repaired)

		Expect(errs.IsSevere()).To(BeFalse())
		Expect(errs.Warning).To(ConsistOf(HaveField("Message",
			ContainSubstring("drift detection skipped, the previous version no longer resolves"))))
	})
})
