package controller

import (
	"reflect"
	"testing"

	grafanav1alpha1 "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
)

func TestBuildNotificationPolicy(t *testing.T) {
	spec := grafanav1alpha1.GrafanaNotificationPolicySpec{
		Receiver:       "slack-alerts",
		GroupBy:        []string{"alertname"},
		GroupWait:      "30s",
		GroupInterval:  "5m",
		RepeatInterval: "4h",
		Routes: []grafanav1alpha1.NotificationPolicyRoute{
			{
				Receiver: "pagerduty",
				Continue: true,
				Matchers: []grafanav1alpha1.NotificationPolicyMatcher{
					{Label: "team", Match: "=", Value: "backend"},
				},
			},
		},
	}

	policy := buildNotificationPolicy(spec)

	if policy.Receiver != "slack-alerts" {
		t.Errorf("expected root receiver %q, got %q", "slack-alerts", policy.Receiver)
	}
	if len(policy.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(policy.Routes))
	}
	if policy.Routes[0].Receiver != "pagerduty" || !policy.Routes[0].Continue {
		t.Errorf("unexpected route: %+v", policy.Routes[0])
	}
	wantMatcher := grafana.NotificationRouteMatcher{"team", "=", "backend"}
	if !reflect.DeepEqual(policy.Routes[0].Matchers, []grafana.NotificationRouteMatcher{wantMatcher}) {
		t.Errorf("unexpected route matchers: %+v", policy.Routes[0].Matchers)
	}
}

func TestBuildNotificationPolicyRootMatchersBecomeRoute(t *testing.T) {
	spec := grafanav1alpha1.GrafanaNotificationPolicySpec{
		Receiver: "slack-alerts",
		Matchers: []grafanav1alpha1.NotificationPolicyMatcher{
			{Label: "severity", Match: "=~", Value: "critical|warning"},
		},
		Routes: []grafanav1alpha1.NotificationPolicyRoute{
			{Receiver: "pagerduty"},
		},
	}

	policy := buildNotificationPolicy(spec)

	if len(policy.Routes) != 2 {
		t.Fatalf("expected 2 routes (root matchers + explicit), got %d", len(policy.Routes))
	}
	// Root-level matchers must come first, routed to the spec receiver.
	first := policy.Routes[0]
	if first.Receiver != "slack-alerts" {
		t.Errorf("expected first route receiver %q, got %q", "slack-alerts", first.Receiver)
	}
	wantMatcher := grafana.NotificationRouteMatcher{"severity", "=~", "critical|warning"}
	if !reflect.DeepEqual(first.Matchers, []grafana.NotificationRouteMatcher{wantMatcher}) {
		t.Errorf("unexpected first route matchers: %+v", first.Matchers)
	}
	if policy.Routes[1].Receiver != "pagerduty" {
		t.Errorf("expected explicit route preserved, got %+v", policy.Routes[1])
	}
}

func TestBuildNotificationPolicyNoMatchers(t *testing.T) {
	policy := buildNotificationPolicy(grafanav1alpha1.GrafanaNotificationPolicySpec{Receiver: "default"})
	if len(policy.Routes) != 0 {
		t.Errorf("expected no routes, got %+v", policy.Routes)
	}
}
