/*
Copyright 2022 DAVID BRASSELY.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"context"
	"crypto/tls"
	"embed"
	"fmt"

	"io/fs"
	"os"
	"strings"

	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/am/amcontext"
	amapplication "github.com/gravitee-io/gravitee-kubernetes-operator/controllers/am/application"
	amcertificate "github.com/gravitee-io/gravitee-kubernetes-operator/controllers/am/certificate"
	amclientsecret "github.com/gravitee-io/gravitee-kubernetes-operator/controllers/am/clientsecret"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/am/identityprovider"
	amreporter "github.com/gravitee-io/gravitee-kubernetes-operator/controllers/am/reporter"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/am/securitydomain"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/apidefinition"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/apiresource"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/ingress"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/notification"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/drift"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/search"
	v1 "k8s.io/api/networking/v1"

	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/sharedpolicygroups"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/gateway-api/backendtlspolicy"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/gateway-api/gateway"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/gateway-api/gatewayclass"
	parameters "github.com/gravitee-io/gravitee-kubernetes-operator/controllers/gateway-api/gatewayclassparameters"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/gateway-api/httproute"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/gateway-api/kafkaroute"

	amappAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/amapplication"
	amcertAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/amcertificate"
	amcsAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/amclientsecret"
	amctxAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/amctx"
	amidpAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/amidentityprovider"
	amrepAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/amreporter"
	amsdAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/amsecuritydomain"
	v2Admission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/api/v2"
	v4Admission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/api/v4"
	appAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/application"
	authzEntityAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/authzentity"
	authzPdpAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/authzpdp"
	authzPolicyAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/authzpolicy"
	authzSchemaAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/authzschema"
	catalogMcpServerAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/catalogmcpserver"
	dictAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/dictionary"
	documentationAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/docs"
	groupAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/group"
	mcpProxyAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/mcpproxy"
	mctxAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/mctx"
	spgAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/policygroups"
	portalAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/portal"
	portalLinkAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/portallink"
	portalListingAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/portallisting"
	themeAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/portaltheme"
	resourceAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/resource"
	subAdmission "github.com/gravitee-io/gravitee-kubernetes-operator/internal/admission/subscription"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/deprecation"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/log"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	wk "github.com/gravitee-io/gravitee-kubernetes-operator/internal/webhook"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/yaml"

	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/application"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/authzentity"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/authzpdp"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/authzpolicy"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/authzschema"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/catalogmcpserver"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/dictionary"
	documentation "github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/docs"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/group"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/mcpproxy"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/portal"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/portallink"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/portallisting"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/portaltheme"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/subscription"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/env"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/watch"

	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"

	// Import all Kubernetes client auth plugins (e.g. Azure, GCP, OIDC, etc.)
	// to ensure that exec-entrypoint and run can make use of them.

	_ "k8s.io/client-go/plugin/pkg/client/auth"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/v1alpha1"
	"github.com/gravitee-io/gravitee-kubernetes-operator/controllers/apim/managementcontext"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	runtimeUtil "k8s.io/apimachinery/pkg/util/runtime"
	cliScheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	ctrlconfig "sigs.k8s.io/controller-runtime/pkg/config"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/metrics/filters"
	metricServer "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	//+kubebuilder:scaffold:imports
)

var (
	scheme = runtime.NewScheme()

	//go:embed crds
	crds embed.FS
)

func init() {
	runtimeUtil.Must(cliScheme.AddToScheme(scheme))

	runtimeUtil.Must(v1alpha1.AddToScheme(scheme))
	//+kubebuilder:scaffold:scheme
}

func main() {
	var webhookServer webhook.Server
	if env.Config.EnableWebhook {
		webhookServer = createWebhookServer()
	}

	if env.Config.HTTPClientInsecureSkipVerify {
		log.Global.Warn("TLS certificates verification is skipped for APIM HTTP client")
	}

	if env.Config.EnableTemplating {
		log.Global.Warn(deprecation.TemplatingNotice)
	}

	log.Global.Infof("Probes server listens on %s", env.GetProbesAddr())

	if env.Config.EnableWebhook {
		log.Global.Infof("Webhook server listens on :%d", env.Config.WebhookPort)
	}

	if env.Config.EnableMetrics {
		log.Global.Infof("Metrics server listens on %s", env.GetMetricsAddr())
	}

	metricsOpts := metricServer.Options{
		BindAddress:    env.GetMetricsAddr(),
		SecureServing:  env.Config.SecureMetrics,
		CertDir:        env.Config.MetricsCertDir,
		FilterProvider: filters.WithAuthenticationAndAuthorization,
	}

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:                 scheme,
		Metrics:                metricsOpts,
		WebhookServer:          webhookServer,
		HealthProbeBindAddress: env.GetProbesAddr(),
		LeaderElection:         env.Config.EnableLeaderElection,
		LeaderElectionID:       "24d975d3.gravitee.io",
		Cache:                  buildCacheOptions(env.Config.NS),
		Controller: ctrlconfig.Controller{
			MaxConcurrentReconciles: env.Config.MaxConcurrentReconciles,
		},
	})

	if err != nil {
		log.Global.Error(err, "Unable to configure manager")
		os.Exit(1)
	}

	k8s.RegisterClient(k8s.RecordSecretReads(mgr.GetClient()))

	const cannotStartError = "Unable to start manager"

	if env.Config.ApplyCRDs {
		if err = applyCRDs(); err != nil {
			log.Global.Error(err, "Unable to apply custom resource definitions")
			os.Exit(1)
		}
	}

	if err = mgr.AddReadyzCheck("api-context-paths", search.ContextPathsReady(mgr.GetCache())); err != nil {
		log.Global.Error(err, cannotStartError)
		os.Exit(1)
	}

	if err = search.InitCache(context.Background(), mgr.GetCache()); err != nil {
		log.Global.Error(err, cannotStartError)
		os.Exit(1)
	}

	registerAPIMControllers(mgr)
	registerAMControllers(mgr)

	if err = mgr.Add(deprecation.StartupNotice{
		Client:    mgr.GetClient(),
		Recorder:  mgr.GetEventRecorderFor("deprecation-notice"),
		Ingresses: env.Config.EnableIngress,
	}); err != nil {
		log.Global.Error(err, cannotStartError)
		os.Exit(1)
	}

	if env.Config.EnableGatewayAPI {
		registerGatewayAPIsControllers(mgr)
	}

	if env.Config.EnableWebhook {
		err = setupAdmissionWebhooks(mgr)
		if err != nil {
			log.Global.Error(err, cannotStartError)
			os.Exit(1)
		}
	}

	if env.Config.DriftDetection.Enabled {
		if env.Config.EnableWebhook {
			log.Global.Info("Drift detection is enabled")
			log.Global.Infof("Drift detection policy is: %s", env.Config.DriftDetection.Policy)
			log.Global.Infof("Drift detection 'on missing remote' policy is: %s", env.Config.DriftDetection.OnRemoteMissing)
			log.Global.Infof("Drift detection 'on fetch failure' policy is: %s", env.Config.DriftDetection.OnFetchFailure)
		} else {
			log.Global.Info("Drift detection required webhooks to be enabled")
			os.Exit(1)
		}
	}
	// Always init as user may force at the CRD level
	drift.Init()

	//+kubebuilder:scaffold:builder

	AddZChecks(mgr)

	log.Global.Info("Starting manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		log.Global.Error(err, cannotStartError)
		os.Exit(1)
	}
}

func buildCacheOptions(ns string) cache.Options {
	if ns == "" {
		log.Global.Info("Listening to all namespaces")
		return cache.Options{}
	}
	defaultNamespaces := map[string]cache.Config{}
	configNamespaces := strings.Split(env.Config.NS, ",")
	for _, ns := range configNamespaces {
		log.Global.Infof("Listening to namespace %s", ns)
		defaultNamespaces[ns] = cache.Config{}
	}
	return cache.Options{
		DefaultNamespaces: defaultNamespaces,
	}
}

func registerAPIMControllers(mgr manager.Manager) {
	if err := (&managementcontext.Reconciler{
		Client:   k8s.GetClient(),
		Scheme:   mgr.GetScheme(),
		Recorder: mgr.GetEventRecorderFor("managementcontext-controller"),
		Watcher:  watch.New(context.Background(), k8s.GetClient(), &v1alpha1.ManagementContextList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for management contexts")
		os.Exit(1)
	}

	if err := (&apidefinition.Reconciler{
		Client:   k8s.GetClient(),
		Scheme:   mgr.GetScheme(),
		Recorder: mgr.GetEventRecorderFor("apidefinitionv2-controller"),
		Watcher:  watch.New(context.Background(), k8s.GetClient(), &v1alpha1.ApiDefinitionList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for API definitions")
		os.Exit(1)
	}

	if env.Config.EnableIngress {
		log.Global.Warn(deprecation.IngressNotice)
		if err := (&ingress.Reconciler{
			Client:   k8s.GetClient(),
			Scheme:   mgr.GetScheme(),
			Recorder: mgr.GetEventRecorderFor("ingress-controller"),
			Watcher:  watch.New(context.Background(), k8s.GetClient(), &v1.IngressList{}),
		}).SetupWithManager(mgr); err != nil {
			log.Global.Error(err, "Unable to create controller for ingresses")
			os.Exit(1)
		}
	}

	if err := (&apiresource.Reconciler{
		Client:   k8s.GetClient(),
		Scheme:   mgr.GetScheme(),
		Recorder: mgr.GetEventRecorderFor("apiresource-controller"),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for API resources")
		os.Exit(1)
	}

	if err := (&notification.Reconciler{
		Scheme:   mgr.GetScheme(),
		Client:   mgr.GetClient(),
		Recorder: mgr.GetEventRecorderFor("notification-controller"),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for notification")
		os.Exit(1)
	}

	registerAPIMAutomationAPIControllers(mgr)

}

func registerAPIMAutomationAPIControllers(mgr manager.Manager) {
	if err := (&apidefinition.V4Reconciler{
		Lifecycle: apidefinition.NewV4Lifecycle(),
		Client:    k8s.GetClient(),
		Scheme:    mgr.GetScheme(),
		Recorder:  mgr.GetEventRecorderFor("apiv4definition-controller"),
		Watcher:   watch.New(context.Background(), k8s.GetClient(), &v1alpha1.ApiV4DefinitionList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for API v4 definitions")
		os.Exit(1)
	}

	if err := (&application.Reconciler{
		Client:    k8s.GetClient(),
		Lifecycle: application.NewLifecycle(),
		Scheme:    mgr.GetScheme(),
		Recorder:  mgr.GetEventRecorderFor("application-controller"),
		Watcher:   watch.New(context.Background(), k8s.GetClient(), &v1alpha1.ApplicationList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for applications")
		os.Exit(1)
	}

	if err := (&subscription.Reconciler{
		Scheme:    mgr.GetScheme(),
		Client:    mgr.GetClient(),
		Lifecycle: subscription.NewLifecycle(),
		Recorder:  mgr.GetEventRecorderFor("subscription-controller"),
		Watcher:   watch.New(context.Background(), k8s.GetClient(), &v1alpha1.SubscriptionList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for subscriptions")
		os.Exit(1)
	}

	if err := (&group.Reconciler{
		Scheme:    mgr.GetScheme(),
		Client:    mgr.GetClient(),
		Lifecycle: group.NewLifecycle(),
		Recorder:  mgr.GetEventRecorderFor("group-controller"),
		Watcher:   watch.New(context.Background(), k8s.GetClient(), &v1alpha1.GroupList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for groups")
		os.Exit(1)
	}

	if err := (&sharedpolicygroups.Reconciler{
		Scheme:    mgr.GetScheme(),
		Client:    mgr.GetClient(),
		Lifecycle: sharedpolicygroups.NewLifecycle(),
		Recorder:  mgr.GetEventRecorderFor("sharedpolicygroups-controller"),
		Watcher:   watch.New(context.Background(), k8s.GetClient(), &v1alpha1.SharedPolicyGroupList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for shared policy groups")
		os.Exit(1)
	}

	if err := (&dictionary.Reconciler{
		Scheme:    mgr.GetScheme(),
		Client:    mgr.GetClient(),
		Recorder:  mgr.GetEventRecorderFor("dictionary-controller"),
		Watcher:   watch.New(context.Background(), k8s.GetClient(), &v1alpha1.DictionaryList{}),
		Lifecycle: dictionary.NewLifecycle(),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for dictionaries")
		os.Exit(1)
	}

	if err := (&portal.Reconciler{
		Scheme:   mgr.GetScheme(),
		Client:   mgr.GetClient(),
		Recorder: mgr.GetEventRecorderFor("portal-controller"),
		Watcher:  watch.New(context.Background(), k8s.GetClient(), &v1alpha1.PortalList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for portals")
		os.Exit(1)
	}

	if err := (&portallisting.Reconciler{
		Scheme:   mgr.GetScheme(),
		Client:   mgr.GetClient(),
		Recorder: mgr.GetEventRecorderFor("portallisting-controller"),
		Watcher:  watch.New(context.Background(), k8s.GetClient(), &v1alpha1.PortalListingList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for portal listings")
		os.Exit(1)
	}

	if err := (&portallink.Reconciler{
		Scheme:   mgr.GetScheme(),
		Client:   mgr.GetClient(),
		Recorder: mgr.GetEventRecorderFor("portallink-controller"),
		Watcher:  watch.New(context.Background(), k8s.GetClient(), &v1alpha1.PortalLinkList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for portal links")
		os.Exit(1)
	}

	if err := (&documentation.Reconciler{
		Scheme:   mgr.GetScheme(),
		Client:   mgr.GetClient(),
		Recorder: mgr.GetEventRecorderFor("documentation-controller"),
		Watcher:  watch.New(context.Background(), k8s.GetClient(), &v1alpha1.DocumentationList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for documentations")
		os.Exit(1)
	}

	if err := (&portaltheme.Reconciler{
		Scheme:   mgr.GetScheme(),
		Client:   mgr.GetClient(),
		Recorder: mgr.GetEventRecorderFor("portaltheme-controller"),
		Watcher:  watch.New(context.Background(), k8s.GetClient(), &v1alpha1.PortalThemeList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for portal themes")
		os.Exit(1)
	}

	if err := (&catalogmcpserver.Reconciler{
		Scheme:    mgr.GetScheme(),
		Client:    mgr.GetClient(),
		Lifecycle: catalogmcpserver.NewLifecycle(),
		Recorder:  mgr.GetEventRecorderFor("catalogmcpserver-controller"),
		Watcher:   watch.New(context.Background(), k8s.GetClient(), &v1alpha1.CatalogMcpServerList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for catalog mcp servers")
		os.Exit(1)
	}

	if err := (&mcpproxy.Reconciler{
		Scheme:    mgr.GetScheme(),
		Client:    mgr.GetClient(),
		Lifecycle: mcpproxy.NewLifecycle(),
		Recorder:  mgr.GetEventRecorderFor("mcpproxy-controller"),
		Watcher:   watch.New(context.Background(), k8s.GetClient(), &v1alpha1.McpProxyList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for mcp proxies")
		os.Exit(1)
	}

	if err := (&authzpdp.Reconciler{
		Scheme:    mgr.GetScheme(),
		Client:    mgr.GetClient(),
		Lifecycle: authzpdp.NewLifecycle(),
		Recorder:  mgr.GetEventRecorderFor("authzpdp-controller"),
		Watcher:   watch.New(context.Background(), k8s.GetClient(), &v1alpha1.AuthzPdpList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for authz pdps")
		os.Exit(1)
	}

	if err := (&authzschema.Reconciler{
		Scheme:    mgr.GetScheme(),
		Client:    mgr.GetClient(),
		Lifecycle: authzschema.NewLifecycle(),
		Recorder:  mgr.GetEventRecorderFor("authzschema-controller"),
		Watcher:   watch.New(context.Background(), k8s.GetClient(), &v1alpha1.AuthzSchemaList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for authz schemas")
		os.Exit(1)
	}

	if err := (&authzentity.Reconciler{
		Scheme:    mgr.GetScheme(),
		Client:    mgr.GetClient(),
		Lifecycle: authzentity.NewLifecycle(),
		Recorder:  mgr.GetEventRecorderFor("authzentity-controller"),
		Watcher:   watch.New(context.Background(), k8s.GetClient(), &v1alpha1.AuthzEntityList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for authz entities")
		os.Exit(1)
	}

	if err := (&authzpolicy.Reconciler{
		Scheme:    mgr.GetScheme(),
		Client:    mgr.GetClient(),
		Lifecycle: authzpolicy.NewLifecycle(),
		Recorder:  mgr.GetEventRecorderFor("authzpolicy-controller"),
		Watcher:   watch.New(context.Background(), k8s.GetClient(), &v1alpha1.AuthzPolicyList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for authz policies")
		os.Exit(1)
	}
}

func registerGatewayAPIsControllers(mgr ctrl.Manager) {
	runtimeUtil.Must(gwAPIv1.SchemeBuilder.AddToScheme(scheme))

	if err := (&parameters.Reconciler{
		Scheme:   mgr.GetScheme(),
		Recorder: mgr.GetEventRecorderFor("gravitee-gateway-controller"),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for gravitee gateway")
		os.Exit(1)
	}

	if err := (&gatewayclass.Reconciler{
		Scheme:   mgr.GetScheme(),
		Recorder: mgr.GetEventRecorderFor("gateway-class-controller"),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for gateway class")
		os.Exit(1)
	}

	if err := (&gateway.Reconciler{
		Scheme:   mgr.GetScheme(),
		Recorder: mgr.GetEventRecorderFor("gateway-controller"),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for gateway")
		os.Exit(1)
	}

	if err := (&httproute.Reconciler{
		Scheme:   mgr.GetScheme(),
		Recorder: mgr.GetEventRecorderFor("http-route"),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for HTTP route")
		os.Exit(1)
	}

	if err := (&kafkaroute.Reconciler{
		Scheme:   mgr.GetScheme(),
		Recorder: mgr.GetEventRecorderFor("kafka-route"),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for Kafka route")
		os.Exit(1)
	}

	if err := (&backendtlspolicy.Reconciler{
		Scheme:   mgr.GetScheme(),
		Recorder: mgr.GetEventRecorderFor("backend-tls-policy"),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for BackendTLSPolicy")
		os.Exit(1)
	}
}

func registerAMControllers(mgr manager.Manager) {
	if err := (&amcontext.Reconciler{
		Client:   k8s.GetClient(),
		Scheme:   mgr.GetScheme(),
		Recorder: mgr.GetEventRecorderFor("amcontext-controller"),
		Watcher:  watch.New(context.Background(), k8s.GetClient(), &v1alpha1.AMContextList{}),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for AM contexts")
		os.Exit(1)
	}

	if err := (&securitydomain.Reconciler{
		Client:    k8s.GetClient(),
		Scheme:    mgr.GetScheme(),
		Recorder:  mgr.GetEventRecorderFor("amsecuritydomains-controller"),
		Watcher:   watch.New(context.Background(), k8s.GetClient(), &v1alpha1.AMSecurityDomainList{}),
		Lifecycle: securitydomain.NewLifecycle(),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for AM security domains")
		os.Exit(1)
	}

	if err := (&identityprovider.Reconciler{
		Client:    k8s.GetClient(),
		Scheme:    mgr.GetScheme(),
		Recorder:  mgr.GetEventRecorderFor("amidentityproviders-controller"),
		Watcher:   watch.New(context.Background(), k8s.GetClient(), &v1alpha1.AMIdentityProviderList{}),
		Lifecycle: identityprovider.NewLifecycle(),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for AM identity providers")
		os.Exit(1)
	}

	if err := (&amcertificate.Reconciler{
		Client:    k8s.GetClient(),
		Scheme:    mgr.GetScheme(),
		Recorder:  mgr.GetEventRecorderFor("amcertificates-controller"),
		Watcher:   watch.New(context.Background(), k8s.GetClient(), &v1alpha1.AMCertificateList{}),
		Lifecycle: amcertificate.NewLifecycle(),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for AM certificates")
		os.Exit(1)
	}

	if err := (&amreporter.Reconciler{
		Client:    k8s.GetClient(),
		Scheme:    mgr.GetScheme(),
		Recorder:  mgr.GetEventRecorderFor("amreporters-controller"),
		Watcher:   watch.New(context.Background(), k8s.GetClient(), &v1alpha1.AMReporterList{}),
		Lifecycle: amreporter.NewLifecycle(),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for AM reporters")
		os.Exit(1)
	}

	if err := (&amapplication.Reconciler{
		Client:    k8s.GetClient(),
		Scheme:    mgr.GetScheme(),
		Recorder:  mgr.GetEventRecorderFor("amapplications-controller"),
		Watcher:   watch.New(context.Background(), k8s.GetClient(), &v1alpha1.AMApplicationList{}),
		Lifecycle: amapplication.NewLifecycle(),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for AM applications")
		os.Exit(1)
	}

	if err := (&amclientsecret.Reconciler{
		Client:    k8s.GetClient(),
		Scheme:    mgr.GetScheme(),
		Recorder:  mgr.GetEventRecorderFor("amclientsecrets-controller"),
		Watcher:   watch.New(context.Background(), k8s.GetClient(), &v1alpha1.AMClientSecretList{}),
		Lifecycle: amclientsecret.NewLifecycle(),
	}).SetupWithManager(mgr); err != nil {
		log.Global.Error(err, "Unable to create controller for AM client secrets")
		os.Exit(1)
	}
}

func applyCRDs() error {
	client := dynamic.NewForConfigOrDie(ctrl.GetConfigOrDie())
	ctx := context.Background()

	version := schema.GroupVersionResource{
		Group:    "apiextensions.k8s.io",
		Version:  "v1",
		Resource: "customresourcedefinitions",
	}

	return fs.WalkDir(crds, "crds", func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if d.IsDir() {
			return nil
		}

		if strings.Contains(path, "gateway-api") && shouldSkipGatewayCRDs() {
			return nil
		}

		b, err := fs.ReadFile(crds, path)
		if err != nil {
			return err
		}

		// sigs.k8s.io/yaml, as kubectl and helm use: it keeps a plain scalar that looks like a date
		// (an MCP protocol version enum value) a string, where a YAML decoder yields a timestamp.
		obj := make(map[string]interface{})
		if err = yaml.Unmarshal(b, &obj); err != nil {
			return err
		}

		opts := metav1.ApplyOptions{Force: true, FieldManager: "gravitee.io/operator"}
		crd := &unstructured.Unstructured{Object: obj}

		isGatewayAPIExtension := crd.GetAnnotations()[core.Extends] == gwAPIv1.GroupName
		if isGatewayAPIExtension && !env.Config.EnableGatewayAPI {
			return nil
		}

		if crd, err = client.Resource(version).Apply(ctx, crd.GetName(), crd, opts); err == nil {
			log.Global.Infof("Applied resource definition [%s]", crd.GetName())
		}

		return err
	})
}

func shouldSkipGatewayCRDs() bool {
	return !env.Config.EnableGatewayAPI || !env.Config.ApplyGatewayAPICRDs
}

func createWebhookServer() webhook.Server {
	tlsOpts := []func(*tls.Config){func(config *tls.Config) {
		config.InsecureSkipVerify = true
	}}

	if env.Config.WebhookClientCAFile != "" {
		requireClientCert, err := wk.RequireClientCert(env.Config.WebhookClientCAFile, env.Config.WebhookClientCommonNames)
		if err != nil {
			log.Global.Error(err, "Unable to configure webhook client certificate verification")
			os.Exit(1)
		}
		tlsOpts = append(tlsOpts, requireClientCert)
		log.Global.Info("Webhook server requires a client certificate")
	}

	var server webhook.Server
	if env.Config.WebhookCertSecret != "" {
		token := patchAdmissionWebhook()
		server = wk.NewPathTokenServer(webhook.NewServer(webhook.Options{
			CertDir:  "/tmp/webhook-server/certs",
			Port:     env.Config.WebhookPort,
			CertName: wk.CertName,
			KeyName:  wk.KeyName,
			TLSOpts:  tlsOpts,
		}), token)
	} else {
		log.Global.Info("Webhook certs managed externally (OLM or cert-manager)")
		server = webhook.NewServer(webhook.Options{
			Port:    env.Config.WebhookPort,
			TLSOpts: tlsOpts,
		})
	}

	return wk.NewMaskingServer(server)
}

func patchAdmissionWebhook() string {
	log.Global.Debug("Setting up Admission Webhook Server")
	webhookPatcher := wk.NewWebhookPatcher()
	svc := env.Config.WebhookService
	ns := env.Config.WebhookNS
	host := strings.Join(
		[]string{
			svc,
			fmt.Sprintf("%s.%s", svc, ns),
			fmt.Sprintf("%s.%s.svc", svc, ns),
			fmt.Sprintf("%s.%s.svc.cluster.local", svc, ns),
		},
		",",
	)
	err := webhookPatcher.CreateSecret(context.Background(), env.Config.WebhookCertSecret, ns, host)
	if err != nil {
		panic(err)
	}

	token, err := webhookPatcher.PathToken(context.Background(), env.Config.WebhookCertSecret, ns)
	if err != nil {
		log.Global.Error(err, "Can not read or store the webhook path token. GKO can not start")
		panic(err)
	}
	paths := wk.NewPaths(scheme, token)

	err = webhookPatcher.UpdateValidatingWebhooks(
		context.Background(),
		env.Config.WebhookValidatingConfigurationName,
		env.Config.WebhookCertSecret,
		ns,
		paths)
	if err != nil {
		log.Global.Error(err, "Can not update the GKO validation webhook configuration. GKO can not start")
		panic(err)
	}

	err = webhookPatcher.UpdateMutatingWebhooks(
		context.Background(),
		env.Config.WebhookMutatingConfigurationName,
		env.Config.WebhookCertSecret,
		ns,
		paths)
	if err != nil {
		log.Global.Error(err, "Can not update the GKO mutation webhook configuration. GKO can not start")
		panic(err)
	}

	return token
}

func setupAdmissionWebhooks(mgr manager.Manager) error {
	if err := (resourceAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (v2Admission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (v4Admission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (appAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (mctxAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (amctxAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (amsdAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (amidpAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (amcertAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (amrepAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (amappAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (amcsAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (subAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (spgAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (groupAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (dictAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (portalAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (portalListingAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (portalLinkAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (documentationAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (themeAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}

	if err := (catalogMcpServerAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (mcpProxyAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (authzPdpAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (authzSchemaAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (authzEntityAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}

	if err := (authzPolicyAdmission.AdmissionCtrl{}).SetupWithManager(mgr); err != nil {
		return err
	}
	return nil
}

func AddZChecks(mgr manager.Manager) {
	if healthCheckErr := mgr.AddHealthzCheck("healthz", healthz.Ping); healthCheckErr != nil {
		log.Global.Error(healthCheckErr, "Unable to set up health check")
		os.Exit(1)
	}

	if readyCheckErr := mgr.AddReadyzCheck("readyz", healthz.Ping); readyCheckErr != nil {
		log.Global.Error(readyCheckErr, "Unable to set up ready check")
		os.Exit(1)
	}
}
