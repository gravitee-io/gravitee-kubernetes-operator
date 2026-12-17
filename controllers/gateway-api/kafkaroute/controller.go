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

package kafkaroute

import (
	"context"
	"errors"
	"time"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/gateway-api/kafkaroute/internal"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/event"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/log"
	coreV1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/record"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	util "sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

const gatewayNotReadyRequeue = 2 * time.Second

type Reconciler struct {
	Scheme   *runtime.Scheme
	Recorder record.EventRecorder
}

func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	route := &v1alpha1.KafkaRoute{}
	if err := k8s.GetClient().Get(ctx, req.NamespacedName, route); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	events := event.NewRecorder(r.Recorder)

	dc := route.DeepCopy()

	err := k8s.CreateOrUpdate(ctx, route, func() error {
		util.AddFinalizer(route, core.KafkaRouteFinalizer)

		if !route.DeletionTimestamp.IsZero() {
			return events.Record(event.Delete, route, func() error {
				util.RemoveFinalizer(route, core.KafkaRouteFinalizer)
				return nil
			})
		}

		return events.Record(event.Update, route, func() error {
			if err := internal.Resolve(ctx, dc); err != nil {
				return err
			}
			if err := internal.Accept(ctx, dc); err != nil {
				return err
			}
			if !internal.IsAccepted(dc) {
				return internal.Unprogram(ctx, dc)
			}
			if err := internal.Program(ctx, dc); err != nil {
				return err
			}
			return nil
		})
	})

	if errors.Is(err, internal.ErrGatewayNotReady) {
		log.Debug(ctx, "Gateway status not ready, requeuing KafkaRoute", "route", req.NamespacedName)
		return ctrl.Result{RequeueAfter: gatewayNotReadyRequeue}, nil
	}

	if err != nil {
		log.ErrorRequeuingReconcile(ctx, err, route)
		return ctrl.Result{}, err
	}

	dc.Status.DeepCopyInto(&route.Status)
	if err := k8s.UpdateStatus(ctx, route); err != nil {
		log.ErrorRequeuingReconcile(ctx, err, route)
		return ctrl.Result{}, err
	}

	log.InfoEndReconcile(ctx, route)
	return ctrl.Result{}, nil
}

func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&v1alpha1.KafkaRoute{}).
		Watches(&gwAPIv1.ReferenceGrant{}, internal.WatchReferenceGrants()).
		Watches(&gwAPIv1.Gateway{}, internal.WatchGateways()).
		Watches(
			&coreV1.Namespace{}, internal.WatchNamespaces(),
			builder.WithPredicates(predicate.LabelChangedPredicate{}),
		).
		Complete(r)
}
