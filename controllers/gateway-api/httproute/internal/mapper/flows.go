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

package mapper

import (
	"context"
	"fmt"

	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/base"
	v4 "github.com/gravitee-io/gravitee-kubernetes-operator/api/model/api/v4"
	"github.com/gravitee-io/gravitee-kubernetes-operator/api/model/utils"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/el"
	"github.com/gravitee-io/gravitee-kubernetes-operator/internal/k8s"
	gwAPIv1 "sigs.k8s.io/gateway-api/apis/v1"
)

const (
	contextPathEqualsCondition = el.Expression("#request.contextPath eq '%s'")
	pathInfoEqualsCondition    = el.Expression("#request.pathInfo eq '%s'")
	pathInfoMatchesCondition   = el.Expression("#request.pathInfo matches '%s'")
	headerEqualsCondition      = el.Expression("#request.headers['%s'][0] eq '%s'")
	headerMatchesCondition     = el.Expression("#request.headers['%s'][0] matches '%s'")
	paramEqualsCondition       = el.Expression("#request.params['%s'][0] eq '%s'")
	paramMatchesCondition      = el.Expression("#request.params['%s'][0] matches '%s'")

	routingPolicyName = "dynamic-routing"
	routingRulesKey   = "rules"
	routingPatternKey = "pattern"
	routingPattern    = `(.*)`
	routingURLKey     = "url"

	endpointMatcherPattern = "%s:{#group[0]}"

	// Per Gateway API spec, method match (rank 3) has higher precedence than
	// header count (rank 4) and query param count (rank 5). This bonus ensures
	// flows with a method match sort before flows that only match on headers/params.
	methodPrecedenceBonus = 100

	// Per Gateway API spec, header matches (rank 4) have higher precedence than
	// query param matches (rank 5). Each header contributes more to flow weight
	// than each query param.
	headerWeight     = 10
	queryParamWeight = 1
)

type weightedFlow struct {
	Flow   *v4.Flow
	Weight int
}

func buildFlowsWithPrefix(ctx context.Context, route *gwAPIv1.HTTPRoute, prefix string) ([]*v4.Flow, error) {
	weightedFlows := make([]weightedFlow, 0)

	isolationExclusions, err := computeIsolationExclusions(ctx, route)
	if err != nil {
		return nil, err
	}

	for ruleIndex, rule := range route.Spec.Rules {
		for matchIndex, match := range rule.Matches {
			conditionsExpressions := buildFlowConditionExpressions(match)
			conditionsExpressions = append(conditionsExpressions, isolationExclusions...)

			flow, err := createRuleMatchFlow(
				ctx, route, rule, ruleIndex, match, matchIndex, conditionsExpressions, prefix,
			)
			if err != nil {
				return nil, err
			}
			weight := computeFlowWeight(match)
			weightedFlows = append(weightedFlows, weightedFlow{Flow: flow, Weight: weight})
		}
	}
	return sortFlows(weightedFlows), nil
}

// computeFlowWeight implements Gateway API spec precedence:
// path conditions (implicit) < query params < headers < method.
func computeFlowWeight(match gwAPIv1.HTTPRouteMatch) int {
	weight := 1 // base path condition always present
	if match.Method != nil {
		weight += methodPrecedenceBonus
	}
	weight += len(match.Headers) * headerWeight
	weight += len(match.QueryParams) * queryParamWeight
	return weight
}

// must appear first in the list and in the same order as defined.
func sortFlows(weightedFlows []weightedFlow) []*v4.Flow {
	flows := []*v4.Flow{}
	maxWeight := getMaxWeight(weightedFlows)
	for len(flows) != len(weightedFlows) {
		for _, wf := range weightedFlows {
			if wf.Weight == maxWeight {
				flows = append(flows, wf.Flow)
			}
		}
		maxWeight--
	}
	return flows
}

func getMaxWeight(weightedFlows []weightedFlow) int {
	maxWeight := 0
	for i := range weightedFlows {
		if weightedFlows[i].Weight > maxWeight {
			maxWeight = weightedFlows[i].Weight
		}
	}
	return maxWeight
}

func createRuleMatchFlow(
	ctx context.Context,
	route *gwAPIv1.HTTPRoute,
	rule gwAPIv1.HTTPRouteRule,
	ruleIndex int,
	match gwAPIv1.HTTPRouteMatch,
	matchIndex int,
	conditionsExpressions []el.Expression,
	prefix string,
) (*v4.Flow, error) {
	hasUnresolvedBackend, err := hasUnresolvedBackendForRule(ctx, route, rule)
	if err != nil {
		return nil, err
	}
	hasInvalidGrants, err := hasInvalidValidGrantForRule(ctx, route, rule)
	if err != nil {
		return nil, err
	}

	switch {
	case hasInvalidBackendKindForRule(rule):
		return buildRuleErrorFlow("Invalid backend reference kind", match, conditionsExpressions), nil
	case hasUnresolvedBackend:
		return buildRuleErrorFlow("Unresolved backend reference", match, conditionsExpressions), nil
	case hasInvalidGrants:
		return buildRuleErrorFlow("Invalid reference grant", match, conditionsExpressions), nil
	case len(rule.BackendRefs) == 0 && !hasResponseFilter(rule):
		return buildRuleErrorFlow("No backend references", match, conditionsExpressions), nil
	default:
		return buildRoutingFlow(ctx, route, rule, ruleIndex, match, matchIndex, conditionsExpressions, prefix), nil
	}
}

func buildRoutingFlow(
	ctx context.Context,
	route *gwAPIv1.HTTPRoute,
	rule gwAPIv1.HTTPRouteRule,
	ruleIndex int,
	match gwAPIv1.HTTPRouteMatch,
	matchIndex int,
	conditionsExpressions []el.Expression,
	prefix string,
) *v4.Flow {
	flowName := fmt.Sprintf("%srule-%d-match%d", prefix, ruleIndex, matchIndex)
	return &v4.Flow{
		Name:      &flowName,
		Request:   buildRequestFlow(ctx, route, rule, ruleIndex, matchIndex, prefix),
		Response:  buildResponseFlow(rule),
		Enabled:   true,
		Selectors: buildFlowSelectors(match, conditionsExpressions),
	}
}

func buildFlowSelectors(
	match gwAPIv1.HTTPRouteMatch,
	conditionsExpressions []el.Expression,
) []*v4.FlowSelector {
	return []*v4.FlowSelector{
		buildHTTPSelector(match),
		v4.NewConditionSelector(buildCondition(conditionsExpressions)),
	}
}

func buildCondition(conditionsExpressions []el.Expression) string {
	el := el.Empty()
	for _, exp := range conditionsExpressions {
		el = el.And(exp)
	}

	return el.Closed().String()
}

func buildFlowConditionExpressions(match gwAPIv1.HTTPRouteMatch) []el.Expression {
	expressions := []el.Expression{buildPathCondition(match.Path)}
	for _, header := range match.Headers {
		expressions = append(expressions, buildHeaderCondition(header))
	}
	for _, param := range match.QueryParams {
		expressions = append(expressions, buildParamCondition(param))
	}
	return expressions
}

func buildParamCondition(match gwAPIv1.HTTPQueryParamMatch) el.Expression {
	if *match.Type == gwAPIv1.QueryParamMatchExact {
		return paramEqualsCondition.Format(el.Literal(string(match.Name)), el.Literal(match.Value))
	}
	return paramMatchesCondition.Format(el.Literal(string(match.Name)), el.Literal(match.Value))
}

func buildHeaderCondition(match gwAPIv1.HTTPHeaderMatch) el.Expression {
	if *match.Type == gwAPIv1.HeaderMatchExact {
		return headerEqualsCondition.Format(el.Literal(string(match.Name)), el.Literal(match.Value))
	}
	return headerMatchesCondition.Format(el.Literal(string(match.Name)), el.Literal(match.Value))
}

func buildPathCondition(match *gwAPIv1.HTTPPathMatch) el.Expression {
	switch *match.Type {
	case gwAPIv1.PathMatchPathPrefix:
		return contextPathEqualsCondition.Format(el.Literal(addTrailingSlash(*match.Value)))
	case gwAPIv1.PathMatchRegularExpression:
		return contextPathEqualsCondition.Format(el.Literal(rootPath)).
			And(pathInfoMatchesCondition.Format(el.Literal(*match.Value)))
	case gwAPIv1.PathMatchExact:
		return contextPathEqualsCondition.Format(el.Literal(addTrailingSlash(*match.Value))).
			And(pathInfoEqualsCondition.Format(el.Literal(getExpectedPathInfo(*match.Value))))
	default:
		panic(fmt.Sprintf("unsupported path match type: %s", *match.Type))
	}
}

func buildHTTPSelector(match gwAPIv1.HTTPRouteMatch) *v4.FlowSelector {
	methods := []base.HttpMethod{}
	if match.Method != nil {
		methods = append(methods, base.HttpMethod(*match.Method))
	}
	return v4.NewHTTPSelector("/", "STARTS_WITH", methods)
}

func buildRequestFlow(
	ctx context.Context,
	route *gwAPIv1.HTTPRoute,
	rule gwAPIv1.HTTPRouteRule,
	ruleIndex, matchIndex int,
	prefix string,
) []*v4.FlowStep {
	steps := []*v4.FlowStep{}
	if len(rule.BackendRefs) > 0 {
		rewrite := extractURLRewriteFilter(rule.Filters)
		steps = append(steps, buildRoutingStep(ruleIndex, matchIndex, rewrite, prefix))
	}
	steps = append(steps, buildRequestFilters(ctx, route, rule)...)
	steps = append(steps, buildBackendRequestFilters(rule)...)
	return steps
}

func buildResponseFlow(rule gwAPIv1.HTTPRouteRule) []*v4.FlowStep {
	return buildResponseFilters(rule)
}

func buildRoutingStep(ruleIndex, matchIndex int, rewrite *gwAPIv1.HTTPURLRewriteFilter, prefix string) *v4.FlowStep {
	policyName := routingPolicyName
	return v4.NewFlowStep(base.FlowStep{
		Policy:  &policyName,
		Enabled: true,
		Configuration: utils.NewGenericStringMap().
			Put(routingRulesKey, buildRoutingRule(ruleIndex, matchIndex, rewrite, prefix)),
	})
}

func buildRoutingRule(ruleIndex, matchIndex int, rewrite *gwAPIv1.HTTPURLRewriteFilter, prefix string) []interface{} {
	return []interface{}{
		map[string]interface{}{
			routingPatternKey: routingPattern,
			routingURLKey:     buildRoutingTarget(ruleIndex, matchIndex, rewrite, prefix),
		},
	}
}

func buildRoutingTarget(ruleIndex, matchIndex int, rewrite *gwAPIv1.HTTPURLRewriteFilter, prefix string) string {
	endpointGroup := buildEndpointGroupName(ruleIndex, matchIndex, prefix)

	if rewrite == nil || rewrite.Path == nil {
		return fmt.Sprintf(endpointMatcherPattern, endpointGroup)
	}

	rewrittenPath := getRewrittenPath(rewrite.Path)
	return fmt.Sprintf("%s:%s", endpointGroup, rewrittenPath)
}

func buildRuleErrorFlow(
	description string,
	match gwAPIv1.HTTPRouteMatch,
	conditionsExpressions []el.Expression,
) *v4.Flow {
	return &v4.Flow{
		Name:      &description,
		Request:   buildMockErrorFlow(description),
		Enabled:   true,
		Selectors: buildFlowSelectors(match, conditionsExpressions),
	}
}

func buildMockErrorFlow(description string) []*v4.FlowStep {
	policyName := "mock"
	stepName := "Return error"

	configuration := utils.NewGenericStringMap().
		Put("headers", []interface{}{}).
		Put("status", "500")

	return []*v4.FlowStep{
		v4.NewFlowStep(base.FlowStep{
			Name:          &stepName,
			Description:   &description,
			Policy:        &policyName,
			Enabled:       true,
			Configuration: configuration,
		}),
	}
}

func hasResponseFilter(rule gwAPIv1.HTTPRouteRule) bool {
	for _, f := range rule.Filters {
		if f.RequestRedirect != nil {
			return true
		}
	}
	return false
}

func hasInvalidBackendKindForRule(rule gwAPIv1.HTTPRouteRule) bool {
	for _, ref := range rule.BackendRefs {
		if !k8s.IsServiceKind(ref.BackendRef.BackendObjectReference) {
			return true
		}
	}
	return false
}

func hasUnresolvedBackendForRule(
	ctx context.Context,
	route *gwAPIv1.HTTPRoute,
	rule gwAPIv1.HTTPRouteRule,
) (bool, error) {
	for _, ref := range rule.BackendRefs {
		if resolved, err := k8s.IsResolvedBackend(ctx, route, ref); err != nil {
			return false, err
		} else if !resolved {
			return true, nil
		}
	}
	return false, nil
}

func hasInvalidValidGrantForRule(
	ctx context.Context,
	route *gwAPIv1.HTTPRoute,
	rule gwAPIv1.HTTPRouteRule,
) (bool, error) {
	for _, ref := range rule.BackendRefs {
		objectRef := gwAPIv1.ObjectReference{
			Name:      ref.Name,
			Group:     *ref.Group,
			Kind:      *ref.Kind,
			Namespace: ref.Namespace,
		}

		if granted, err := k8s.IsGrantedReference(ctx, route, objectRef); err != nil {
			return true, err
		} else if !granted {
			return true, nil
		}
	}
	return false, nil
}
