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

package manager

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/am/amcontext"
	amapplication "github.com/gravitee-io/gravitee-kubernetes-operator/controllers/am/application"
	amcertificate "github.com/gravitee-io/gravitee-kubernetes-operator/controllers/am/certificate"
	amclientsecret "github.com/gravitee-io/gravitee-kubernetes-operator/controllers/am/clientsecret"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/am/identityprovider"
	amreporter "github.com/gravitee-io/gravitee-kubernetes-operator/controllers/am/reporter"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/am/securitydomain"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/dictionary"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/notification"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/search"

	policygroups "github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/sharedpolicygroups"

	v1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/webhook"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/apidefinition"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/apiresource"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/application"
	documentation "github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/docs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/group"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/ingress"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/managementcontext"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/portal"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/portallink"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/portallisting"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/portaltheme"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/subscription"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s/dynamic"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/watch"

	ctrl "sigs.k8s.io/controller-runtime"

	metrics "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	"sigs.k8s.io/controller-runtime/pkg/client"

	runtimeUtil "k8s.io/apimachinery/pkg/util/runtime"
	clientScheme "k8s.io/client-go/kubernetes/scheme"

	netV1 "k8s.io/api/networking/v1"
	"k8s.io/client-go/rest"
)

const (
	metricsAddr = ":0" // disable metrics
	probeAddr   = ":0" // disable probes
	managerPort = 0
)

var (
	mgr        ctrl.Manager
	restConfig *rest.Config
	startOnce  sync.Once
	// startFailure is what start() panicked with, if it did.
	startFailure any
	cancel       context.CancelFunc
	stopped      = make(chan struct{})
)

// UseConfig points the manager at cfg. Call it before anything touches the manager.
func UseConfig(cfg *rest.Config) {
	if mgr != nil {
		panic("manager already started: set GKO_TEST_ENVTEST=true for envtest suites")
	}
	restConfig = cfg
}

func Instance() ctrl.Manager {
	startOnce.Do(func() {
		defer func() {
			if r := recover(); r != nil {
				startFailure = r
				panic(r)
			}
		}()
		start()
	})
	if startFailure != nil {
		// the Once is spent: report the original failure instead of a nil manager
		panic(fmt.Sprintf("test manager failed to start: %v", startFailure))
	}
	return mgr
}

// Stop shuts the manager down and waits for it to exit, so an envtest
// control plane can stop without open watches.
func Stop() {
	if cancel == nil {
		return
	}
	cancel()
	<-stopped
}

func init() {
	// env.Config is already initialized: set it directly, environment variables are read too early.
	env.Config.HTTPClientInsecureSkipVerify = true
	// enable drift so admission tests exercise it.
	env.Config.DriftDetection.Enabled = true

	if os.Getenv("GKO_TEST_ENVTEST") != "true" {
		Instance()
	}
}

func start() {

	ctx := context.Background()

	scheme := clientScheme.Scheme
	runtimeUtil.Must(clientScheme.AddToScheme(scheme))
	runtimeUtil.Must(v1alpha1.AddToScheme(scheme))
	//+kubebuilder:scaffold:scheme

	cfg := restConfig
	if cfg == nil {
		cfg = ctrl.GetConfigOrDie()
	}
	dynamic.UseConfig(cfg)

	var err error

	mgr, err = ctrl.NewManager(cfg, ctrl.Options{
		Scheme: scheme,
		WebhookServer: webhook.NewServer(webhook.Options{
			Port: managerPort,
		}),
		Metrics:                metrics.Options{BindAddress: metricsAddr},
		HealthProbeBindAddress: probeAddr,
		Cache:                  cache.Options{},
	})

	runtimeUtil.Must(err)

	// register client so that tested code has access to it
	k8s.RegisterClient(mgr.GetClient())

	cache := mgr.GetCache()

	runtimeUtil.Must(search.InitCache(ctx, cache))

	// index event for assertions
	runtimeUtil.Must(
		mgr.GetFieldIndexer().IndexField(
			ctx,
			&v1.Event{},
			"involvedObject.name",
			func(rawObj client.Object) []string {
				event, _ := rawObj.(*v1.Event)
				return []string{event.InvolvedObject.Name}
			},
		),
	)

	runtimeUtil.Must(
		(&apidefinition.Reconciler{
			Client:   mgr.GetClient(),
			Scheme:   mgr.GetScheme(),
			Recorder: mgr.GetEventRecorderFor("apidefinition_controller"),
			Watcher:  watch.New(context.Background(), mgr.GetClient(), &v1alpha1.ApiDefinitionList{}),
		}).SetupWithManager(mgr),
	)

	runtimeUtil.Must(
		(&apidefinition.V4Reconciler{
			Lifecycle: apidefinition.NewV4Lifecycle(),
			Client:    mgr.GetClient(),
			Scheme:    mgr.GetScheme(),
			Recorder:  mgr.GetEventRecorderFor("apiv4definition-controller"),
			Watcher:   watch.New(context.Background(), mgr.GetClient(), &v1alpha1.ApiV4DefinitionList{}),
		}).SetupWithManager(mgr),
	)

	runtimeUtil.Must(
		(&managementcontext.Reconciler{
			Client:   mgr.GetClient(),
			Scheme:   mgr.GetScheme(),
			Recorder: mgr.GetEventRecorderFor("managementcontext_controller"),
			Watcher:  watch.New(context.Background(), mgr.GetClient(), &v1alpha1.ManagementContextList{}),
		}).SetupWithManager(mgr),
	)

	runtimeUtil.Must(
		(&ingress.Reconciler{
			Client:   mgr.GetClient(),
			Scheme:   mgr.GetScheme(),
			Recorder: mgr.GetEventRecorderFor("ingress-controller"),
			Watcher:  watch.New(context.Background(), mgr.GetClient(), &netV1.IngressList{}),
		}).SetupWithManager(mgr),
	)

	runtimeUtil.Must(
		(&apiresource.Reconciler{
			Client:   mgr.GetClient(),
			Scheme:   mgr.GetScheme(),
			Recorder: mgr.GetEventRecorderFor("apiresource-controller"),
		}).SetupWithManager(mgr),
	)

	runtimeUtil.Must(
		(&application.Reconciler{
			Client:    mgr.GetClient(),
			Lifecycle: application.NewLifecycle(),
			Scheme:    mgr.GetScheme(),
			Recorder:  mgr.GetEventRecorderFor("application-controller"),
			Watcher:   watch.New(context.Background(), mgr.GetClient(), &v1alpha1.ApplicationList{}),
		}).SetupWithManager(mgr),
	)

	runtimeUtil.Must((&subscription.Reconciler{
		Scheme:    mgr.GetScheme(),
		Client:    mgr.GetClient(),
		Lifecycle: subscription.NewLifecycle(),
		Recorder:  mgr.GetEventRecorderFor("subscription-controller"),
		Watcher:   watch.New(context.Background(), mgr.GetClient(), &v1alpha1.SubscriptionList{}),
	}).SetupWithManager(mgr))

	runtimeUtil.Must((&group.Reconciler{
		Scheme:    mgr.GetScheme(),
		Client:    mgr.GetClient(),
		Lifecycle: group.NewLifecycle(),
		Recorder:  mgr.GetEventRecorderFor("group-controller"),
		Watcher:   watch.New(context.Background(), mgr.GetClient(), &v1alpha1.GroupList{}),
	}).SetupWithManager(mgr))

	runtimeUtil.Must((&policygroups.Reconciler{
		Scheme:    mgr.GetScheme(),
		Client:    mgr.GetClient(),
		Lifecycle: policygroups.NewLifecycle(),
		Recorder:  mgr.GetEventRecorderFor("sharedpolicygroups-controller"),
		Watcher:   watch.New(context.Background(), mgr.GetClient(), &v1alpha1.SharedPolicyGroupList{}),
	}).SetupWithManager(mgr))

	runtimeUtil.Must((&notification.Reconciler{
		Scheme:   mgr.GetScheme(),
		Client:   mgr.GetClient(),
		Recorder: mgr.GetEventRecorderFor("notification-controller"),
	}).SetupWithManager(mgr))

	runtimeUtil.Must((&dictionary.Reconciler{
		Scheme:    mgr.GetScheme(),
		Client:    mgr.GetClient(),
		Recorder:  mgr.GetEventRecorderFor("dictionary-controller"),
		Watcher:   watch.New(context.Background(), mgr.GetClient(), &v1alpha1.DictionaryList{}),
		Lifecycle: dictionary.NewLifecycle(),
	}).SetupWithManager(mgr))

	runtimeUtil.Must((&portal.Reconciler{
		Scheme:   mgr.GetScheme(),
		Client:   mgr.GetClient(),
		Recorder: mgr.GetEventRecorderFor("portal-controller"),
		Watcher:  watch.New(context.Background(), mgr.GetClient(), &v1alpha1.PortalList{}),
	}).SetupWithManager(mgr))

	runtimeUtil.Must((&portallisting.Reconciler{
		Scheme:   mgr.GetScheme(),
		Client:   mgr.GetClient(),
		Recorder: mgr.GetEventRecorderFor("portallisting-controller"),
		Watcher:  watch.New(context.Background(), mgr.GetClient(), &v1alpha1.PortalListingList{}),
	}).SetupWithManager(mgr))

	runtimeUtil.Must((&portallink.Reconciler{
		Scheme:   mgr.GetScheme(),
		Client:   mgr.GetClient(),
		Recorder: mgr.GetEventRecorderFor("portallink-controller"),
		Watcher:  watch.New(context.Background(), mgr.GetClient(), &v1alpha1.PortalLinkList{}),
	}).SetupWithManager(mgr))

	runtimeUtil.Must((&documentation.Reconciler{
		Scheme:   mgr.GetScheme(),
		Client:   mgr.GetClient(),
		Recorder: mgr.GetEventRecorderFor("documentation-controller"),
		Watcher:  watch.New(context.Background(), mgr.GetClient(), &v1alpha1.DocumentationList{}),
	}).SetupWithManager(mgr))

	runtimeUtil.Must((&portaltheme.Reconciler{
		Scheme:   mgr.GetScheme(),
		Client:   mgr.GetClient(),
		Recorder: mgr.GetEventRecorderFor("portaltheme-controller"),
		Watcher:  watch.New(context.Background(), mgr.GetClient(), &v1alpha1.PortalThemeList{}),
	}).SetupWithManager(mgr))

	runtimeUtil.Must((&amcontext.Reconciler{
		Client:   mgr.GetClient(),
		Scheme:   mgr.GetScheme(),
		Recorder: mgr.GetEventRecorderFor("amcontext-controller"),
		Watcher:  watch.New(context.Background(), mgr.GetClient(), &v1alpha1.AMContextList{}),
	}).SetupWithManager(mgr))

	runtimeUtil.Must((&securitydomain.Reconciler{
		Client:    mgr.GetClient(),
		Lifecycle: securitydomain.NewLifecycle(),
		Scheme:    mgr.GetScheme(),
		Recorder:  mgr.GetEventRecorderFor("amsecuritydomain-controller"),
		Watcher:   watch.New(context.Background(), mgr.GetClient(), &v1alpha1.AMSecurityDomainList{}),
	}).SetupWithManager(mgr))

	runtimeUtil.Must((&identityprovider.Reconciler{
		Client:    mgr.GetClient(),
		Lifecycle: identityprovider.NewLifecycle(),
		Scheme:    mgr.GetScheme(),
		Recorder:  mgr.GetEventRecorderFor("amidentityprovider-controller"),
		Watcher:   watch.New(context.Background(), mgr.GetClient(), &v1alpha1.AMIdentityProviderList{}),
	}).SetupWithManager(mgr))

	runtimeUtil.Must((&amcertificate.Reconciler{
		Client:    mgr.GetClient(),
		Lifecycle: amcertificate.NewLifecycle(),
		Scheme:    mgr.GetScheme(),
		Recorder:  mgr.GetEventRecorderFor("amcertificate-controller"),
		Watcher:   watch.New(context.Background(), mgr.GetClient(), &v1alpha1.AMCertificateList{}),
	}).SetupWithManager(mgr))

	runtimeUtil.Must((&amreporter.Reconciler{
		Client:    mgr.GetClient(),
		Lifecycle: amreporter.NewLifecycle(),
		Scheme:    mgr.GetScheme(),
		Recorder:  mgr.GetEventRecorderFor("amreporter-controller"),
		Watcher:   watch.New(context.Background(), mgr.GetClient(), &v1alpha1.AMReporterList{}),
	}).SetupWithManager(mgr))

	runtimeUtil.Must((&amapplication.Reconciler{
		Client:    mgr.GetClient(),
		Lifecycle: amapplication.NewLifecycle(),
		Scheme:    mgr.GetScheme(),
		Recorder:  mgr.GetEventRecorderFor("amapplication-controller"),
		Watcher:   watch.New(context.Background(), mgr.GetClient(), &v1alpha1.AMApplicationList{}),
	}).SetupWithManager(mgr))

	runtimeUtil.Must((&amclientsecret.Reconciler{
		Client:    mgr.GetClient(),
		Lifecycle: amclientsecret.NewLifecycle(),
		Scheme:    mgr.GetScheme(),
		Recorder:  mgr.GetEventRecorderFor("amclientsecret-controller"),
		Watcher:   watch.New(context.Background(), mgr.GetClient(), &v1alpha1.AMClientSecretList{}),
	}).SetupWithManager(mgr))

	mgrCtx, mgrCancel := context.WithCancel(ctrl.SetupSignalHandler())
	cancel = mgrCancel
	go func() {
		defer close(stopped)
		runtimeUtil.Must(mgr.Start(mgrCtx))
	}()
	<-mgr.Elected()
}
