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

package env

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/core"
)

const (
	CMTemplate404Name                    = "TEMPLATE_404_CONFIG_MAP_NAME"
	CMTemplate404NS                      = "TEMPLATE_404_CONFIG_MAP_NAMESPACE"
	Development                          = "DEV_MODE"
	NS                                   = "NAMESPACE"
	EnableLeaderElection                 = "ENABLE_LEADER_ELECTION"
	ApplyCRDs                            = "APPLY_CRDS"
	EnableMetrics                        = "ENABLE_METRICS"
	SecureMetrics                        = "SECURE_METRICS"
	MetricsCertDir                       = "METRICS_CERT_DIR"
	MetricsPort                          = "METRICS_PORT"
	ProbesPort                           = "PROBES_PORT"
	EnableIngress                        = "ENABLE_INGRESS"
	EnableWebhook                        = "ENABLE_WEBHOOK"
	EnableGatewayAPI                     = "ENABLE_GATEWAY_API"
	GatewayAPISkipAPIDefinition          = "GATEWAY_API_SKIP_API_DEFINITION"
	GatewayAPIMatchAcrossRoutes          = "GATEWAY_API_MATCH_ACROSS_ROUTES"
	ApplyGatewayAPICRDs                  = "APPLY_GATEWAY_API_CRDS"
	WebhookNS                            = "WEBHOOK_NAMESPACE"
	WebhookServiceName                   = "WEBHOOK_SERVICE_NAME"
	WebhookPort                          = "WEBHOOK_SERVICE_PORT"
	WebhookCertSecret                    = "WEBHOOK_CERT_SECRET_NAME"
	WebhookValidatingConfigurationName   = "WEBHOOK_VALIDATING_CONFIGURATION_NAME"
	WebhookMutatingConfigurationName     = "WEBHOOK_MUTATING_CONFIGURATION_NAME"
	WebhookClientCAFile                  = "WEBHOOK_CLIENT_CA_FILE"
	WebhookClientCommonNames             = "WEBHOOK_CLIENT_COMMON_NAMES"
	HttpCLientInsecureSkipCertVerify     = "HTTP_CLIENT_INSECURE_SKIP_CERT_VERIFY"
	HttpClientTimeoutSeconds             = "HTTP_CLIENT_TIMEOUT_SECONDS"
	HttpClientMaxResponseBytes           = "HTTP_CLIENT_MAX_RESPONSE_BYTES"
	HttpClientProxyEnabled               = "HTTP_CLIENT_PROXY_ENABLED"
	HttpClientUseSystemProxy             = "HTTP_CLIENT_PROXY_USE_SYSTEM_PROXY"
	HttpClientProxyURL                   = "HTTP_CLIENT_PROXY_URL"
	HttpClientProxyUsername              = "HTTP_CLIENT_PROXY_USERNAME"
	HttpClientProxyPassword              = "HTTP_CLIENT_PROXY_PASSWORD"
	HttpClientTruststorePath             = "HTTP_CLIENT_TRUSTSTORE_PATH"
	TrueString                           = "true"
	FalseString                          = "false"
	IngressClasses                       = "INGRESS_CLASSES"
	CheckApiContextPathConflictInCluster = "CHECK_API_CONTEXT_PATH_CONFLICT_IN_CLUSTER"
	LogsFormat                           = "LOGS_FORMAT"
	LogsLevel                            = "LOGS_LEVEL"
	LogsLevelCase                        = "LOGS_LEVEL_CASE"
	LogsTimestampField                   = "LOGS_TIMESTAMP_FIELD"
	LogsTimestampFormat                  = "LOGS_TIMESTAMP_FORMAT"
	EnableTemplating                     = "ENABLE_TEMPLATING"
	DriftDetectionEnabled                = "DRIFT_DETECTION_ENABLED"
	DriftDetectionPolicy                 = "DRIFT_DETECTION_POLICY"
	DriftDetectionOnRemoteMissing        = "DRIFT_DETECTION_ON_REMOTE_MISSING"
	DriftDetectionOnFetchFailure         = "DRIFT_DETECTION_ON_FETCH_FAILURE"
	MaxConcurrentReconcilesKey           = "MAX_CONCURRENT_RECONCILES"
	CrossNamespaceSecretRefs             = "CROSS_NAMESPACE_SECRET_REFS"
	CrossNamespaceConfigMapRefs          = "CROSS_NAMESPACE_CONFIGMAP_REFS"
	CrossNamespaceRefsAllow              = "allow"

	// This default are applied when running the app locally.
	defaultWebhookPort             = 9443
	defaultMetricsPort             = 8080
	defaultProbesPort              = 8081
	defaultHttpClientTimeout       = 5
	defaultHttpClientMaxResponse   = 64 << 20
	defaultMaxConcurrentReconciles = 4

	ReconcileStrategy = "RECONCILE_STRATEGY"
)

type HttpProxy struct {
	Enabled        bool
	UseSystemProxy bool
	URL            string
	Username       string
	Password       string
}

var Config = struct {
	NS                                   string
	ApplyCRDs                            bool
	EnableLeaderElection                 bool
	EnableMetrics                        bool
	SecureMetrics                        bool
	MetricsCertDir                       string
	MetricsPort                          int
	ProbesPort                           int
	EnableIngress                        bool
	EnableWebhook                        bool
	EnableGatewayAPI                     bool
	GatewayAPISkipAPIDefinition          bool
	GatewayAPIMatchAcrossRoutes          bool
	ApplyGatewayAPICRDs                  bool
	WebhookNS                            string
	WebhookService                       string
	WebhookPort                          int
	WebhookCertSecret                    string
	WebhookValidatingConfigurationName   string
	WebhookMutatingConfigurationName     string
	WebhookClientCAFile                  string
	WebhookClientCommonNames             []string
	Development                          bool
	CMTemplate404Name                    string
	CMTemplate404NS                      string
	HTTPClientInsecureSkipVerify         bool
	HTTPClientTimeoutSeconds             int
	HTTPClientMaxResponseBytes           int64
	HttpProxy                            HttpProxy
	HttpClientTrustStorePath             string
	IngressClasses                       []string
	CheckApiContextPathConflictInCluster bool
	LogsFormat                           string
	LogsLevel                            string
	LogsLevelCase                        string
	LogsTimestampField                   string
	LogsTimestampFormat                  string
	ReconcileStrategy                    string
	EnableTemplating                     bool
	DriftDetection                       DriftDetection
	MaxConcurrentReconciles              int
	// DenyCrossNamespaceSecretRefs and DenyCrossNamespaceConfigMapRefs refuse the Secret refs and the ConfigMap refs
	// naming another namespace than the resource that declares them.
	DenyCrossNamespaceSecretRefs    bool
	DenyCrossNamespaceConfigMapRefs bool
}{}

func init() {
	Config.NS = os.Getenv(NS)
	Config.EnableLeaderElection = os.Getenv(EnableLeaderElection) == TrueString
	Config.ApplyCRDs = os.Getenv(ApplyCRDs) == TrueString
	Config.Development = os.Getenv(Development) == TrueString
	Config.CMTemplate404Name = os.Getenv(CMTemplate404Name)
	Config.CMTemplate404NS = os.Getenv(CMTemplate404NS)
	Config.HTTPClientInsecureSkipVerify = os.Getenv(HttpCLientInsecureSkipCertVerify) == TrueString

	httpProxy := HttpProxy{
		Enabled:        os.Getenv(HttpClientProxyEnabled) == TrueString,
		UseSystemProxy: os.Getenv(HttpClientUseSystemProxy) == TrueString,
		URL:            os.Getenv(HttpClientProxyURL),
		Username:       os.Getenv(HttpClientProxyUsername),
		Password:       os.Getenv(HttpClientProxyPassword),
	}
	Config.HttpProxy = httpProxy

	Config.HttpClientTrustStorePath = os.Getenv(HttpClientTruststorePath)

	Config.HTTPClientTimeoutSeconds = parseInt(HttpClientTimeoutSeconds, defaultHttpClientTimeout)
	Config.HTTPClientMaxResponseBytes = MaxResponseBytes(os.Getenv(HttpClientMaxResponseBytes))
	Config.EnableMetrics = os.Getenv(EnableMetrics) == TrueString
	Config.SecureMetrics = os.Getenv(SecureMetrics) == TrueString
	Config.MetricsCertDir = os.Getenv(MetricsCertDir)
	Config.MetricsPort = parseInt(MetricsPort, defaultMetricsPort)
	Config.ProbesPort = parseInt(ProbesPort, defaultProbesPort)
	Config.EnableIngress = os.Getenv(EnableIngress) == TrueString
	Config.EnableWebhook = os.Getenv(EnableWebhook) == TrueString
	Config.EnableGatewayAPI = os.Getenv(EnableGatewayAPI) == TrueString
	Config.GatewayAPISkipAPIDefinition = os.Getenv(GatewayAPISkipAPIDefinition) == TrueString
	Config.GatewayAPIMatchAcrossRoutes = os.Getenv(GatewayAPIMatchAcrossRoutes) == TrueString
	Config.ApplyGatewayAPICRDs = os.Getenv(ApplyGatewayAPICRDs) == TrueString
	Config.WebhookNS = os.Getenv(WebhookNS)
	Config.WebhookService = os.Getenv(WebhookServiceName)
	Config.WebhookCertSecret = os.Getenv(WebhookCertSecret)
	Config.WebhookPort = parseInt(WebhookPort, defaultWebhookPort)
	Config.WebhookValidatingConfigurationName = os.Getenv(WebhookValidatingConfigurationName)
	Config.WebhookMutatingConfigurationName = os.Getenv(WebhookMutatingConfigurationName)
	Config.WebhookClientCAFile = os.Getenv(WebhookClientCAFile)
	Config.WebhookClientCommonNames = CommaSeparated(os.Getenv(WebhookClientCommonNames))
	Config.CheckApiContextPathConflictInCluster = os.Getenv(CheckApiContextPathConflictInCluster) == TrueString
	var ingressClass string
	if ingressClass = core.IngressClassAnnotationValue; os.Getenv(IngressClasses) != "" {
		ingressClass = os.Getenv(IngressClasses)
	}
	Config.IngressClasses = strings.Split(ingressClass, ",")
	Config.LogsFormat = os.Getenv(LogsFormat)
	Config.LogsLevel = os.Getenv(LogsLevel)
	Config.LogsLevelCase = os.Getenv(LogsLevelCase)
	Config.LogsTimestampField = os.Getenv(LogsTimestampField)
	Config.LogsTimestampFormat = os.Getenv(LogsTimestampFormat)
	Config.ReconcileStrategy = os.Getenv(ReconcileStrategy)
	Config.EnableTemplating = os.Getenv(EnableTemplating) != FalseString           // enabled by default
	Config.DriftDetection.Enabled = os.Getenv(DriftDetectionEnabled) == TrueString // disabled by default
	Config.DriftDetection.Policy = parseDriftPolicy(DriftDetectionPolicy, DriftPolicyDeny)
	Config.DriftDetection.OnRemoteMissing = parseDriftPolicy(DriftDetectionOnRemoteMissing, DriftPolicyDeny)
	Config.DriftDetection.OnFetchFailure = parseDriftPolicy(DriftDetectionOnFetchFailure, DriftPolicyDeny)
	Config.MaxConcurrentReconciles = parseInt(MaxConcurrentReconcilesKey, defaultMaxConcurrentReconciles)
	Config.DenyCrossNamespaceSecretRefs = DenyCrossNamespaceRefs(os.Getenv(CrossNamespaceSecretRefs))
	Config.DenyCrossNamespaceConfigMapRefs = DenyCrossNamespaceRefs(os.Getenv(CrossNamespaceConfigMapRefs))
}

// DenyCrossNamespaceRefs reads a cross-namespace refs setting: unset, empty or allow (any case) allows them, anything
// else denies them, so that a mistyped value keeps refs in their namespace rather than letting them through.
func DenyCrossNamespaceRefs(value string) bool {
	v := strings.TrimSpace(value)
	return v != "" && !strings.EqualFold(v, CrossNamespaceRefsAllow)
}

func GetMetricsAddr() string {
	if !Config.EnableMetrics {
		return "0" // disables metrics
	}
	return fmt.Sprintf(":%d", Config.MetricsPort)
}

func GetProbesAddr() string {
	return fmt.Sprintf(":%d", Config.ProbesPort)
}

// MaxResponseBytes reads the HTTP_CLIENT_MAX_RESPONSE_BYTES setting: a positive number of bytes, or the
// 64 MiB default for anything else, so that no setting turns the limit off.
func MaxResponseBytes(value string) int64 {
	limit, err := strconv.ParseInt(value, 10, 64)
	if err != nil || limit <= 0 {
		return defaultHttpClientMaxResponse
	}
	return limit
}

func parseInt(key string, defaultValue int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil {
		return defaultValue
	}
	return value
}

// CommaSeparated splits value on commas, trims each entry and drops empty ones.
// Entries may contain spaces, as certificate common names do.
func CommaSeparated(value string) []string {
	var entries []string
	for _, entry := range strings.Split(value, ",") {
		if entry = strings.TrimSpace(entry); entry != "" {
			entries = append(entries, entry)
		}
	}
	return entries
}
