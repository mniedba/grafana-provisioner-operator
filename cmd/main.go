package main

import (
	"context"
	"fmt"
	"os"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	grafanav1alpha1 "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/internal/controller"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
)

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(grafanav1alpha1.AddToScheme(scheme))
}

func main() {
	ctrl.SetLogger(zap.New(zap.UseDevMode(true)))

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:                 scheme,
		HealthProbeBindAddress: ":8081",
		LeaderElection:         os.Getenv("ENABLE_LEADER_ELECTION") == "true",
		LeaderElectionID:       "grafana-provisioner.io",
	})
	if err != nil {
		setupLog.Error(err, "unable to start manager")
		os.Exit(1)
	}

	// Mutations and claim checks use direct reads; informer lag must not transfer ownership.
	reconcileClient, err := client.New(mgr.GetConfig(), client.Options{Scheme: scheme})
	if err != nil {
		setupLog.Error(err, "unable to create reconciliation client")
		os.Exit(1)
	}

	// Resolve Grafana credentials
	grafanaClient, err := buildGrafanaClient(mgr.GetAPIReader())
	if err != nil {
		setupLog.Error(err, "unable to build Grafana client")
		os.Exit(1)
	}

	// Register all controllers
	if err := (&controller.GrafanaOrganizationReconciler{
		Client:        reconcileClient,
		Scheme:        mgr.GetScheme(),
		GrafanaClient: grafanaClient,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "GrafanaOrganization")
		os.Exit(1)
	}

	if err := (&controller.GrafanaUserReconciler{
		Client:        reconcileClient,
		Scheme:        mgr.GetScheme(),
		GrafanaClient: grafanaClient,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "GrafanaUser")
		os.Exit(1)
	}

	if err := (&controller.GrafanaTeamReconciler{
		Client:        reconcileClient,
		Scheme:        mgr.GetScheme(),
		GrafanaClient: grafanaClient,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "GrafanaTeam")
		os.Exit(1)
	}

	if err := (&controller.GrafanaDatasourceReconciler{
		Client:        reconcileClient,
		Scheme:        mgr.GetScheme(),
		GrafanaClient: grafanaClient,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "GrafanaDatasource")
		os.Exit(1)
	}

	if err := (&controller.GrafanaDashboardFolderReconciler{
		Client:        reconcileClient,
		Scheme:        mgr.GetScheme(),
		GrafanaClient: grafanaClient,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "GrafanaDashboardFolder")
		os.Exit(1)
	}

	if err := (&controller.GrafanaDashboardReconciler{
		Client:        reconcileClient,
		Scheme:        mgr.GetScheme(),
		GrafanaClient: grafanaClient,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "GrafanaDashboard")
		os.Exit(1)
	}

	if err := (&controller.GrafanaContactPointReconciler{
		Client:        reconcileClient,
		Scheme:        mgr.GetScheme(),
		GrafanaClient: grafanaClient,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "GrafanaContactPoint")
		os.Exit(1)
	}

	if err := (&controller.GrafanaNotificationPolicyReconciler{
		Client:        reconcileClient,
		Scheme:        mgr.GetScheme(),
		GrafanaClient: grafanaClient,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "GrafanaNotificationPolicy")
		os.Exit(1)
	}

	if err := (&controller.GrafanaAlertRuleReconciler{
		Client:        reconcileClient,
		Scheme:        mgr.GetScheme(),
		GrafanaClient: grafanaClient,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "GrafanaAlertRule")
		os.Exit(1)
	}

	// Health checks
	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up health check")
		os.Exit(1)
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up ready check")
		os.Exit(1)
	}

	setupLog.Info("starting manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "problem running manager")
		os.Exit(1)
	}
}

// buildGrafanaClient resolves Grafana credentials and creates the client.
// It supports two modes:
//  1. Environment variables: GRAFANA_URL, GRAFANA_ADMIN_USER, GRAFANA_ADMIN_PASS
//  2. Kubernetes secret: GRAFANA_URL + GRAFANA_CREDENTIALS_SECRET (name), GRAFANA_CREDENTIALS_NAMESPACE
func buildGrafanaClient(reader client.Reader) (*grafana.Client, error) {
	grafanaURL := os.Getenv("GRAFANA_URL")
	if grafanaURL == "" {
		return nil, fmt.Errorf("GRAFANA_URL environment variable is required")
	}

	if err := grafana.ValidateURL(grafanaURL); err != nil {
		return nil, err
	}

	// Try inline credentials first
	username := os.Getenv("GRAFANA_ADMIN_USER")
	password := os.Getenv("GRAFANA_ADMIN_PASS")

	if username != "" && password != "" {
		setupLog.Info("using inline Grafana credentials")
		return grafana.NewClient(grafanaURL, username, password), nil
	}

	// Try secret reference
	secretName := os.Getenv("GRAFANA_CREDENTIALS_SECRET")
	secretNamespace := os.Getenv("GRAFANA_CREDENTIALS_NAMESPACE")
	if secretNamespace == "" {
		secretNamespace = "default"
	}
	usernameKey := os.Getenv("GRAFANA_CREDENTIALS_USERNAME_KEY")
	if usernameKey == "" {
		usernameKey = "username"
	}
	passwordKey := os.Getenv("GRAFANA_CREDENTIALS_PASSWORD_KEY")
	if passwordKey == "" {
		passwordKey = "password"
	}

	if secretName != "" {
		provider := func(ctx context.Context) (string, string, error) {
			var secret corev1.Secret
			if err := reader.Get(ctx, types.NamespacedName{Name: secretName, Namespace: secretNamespace}, &secret); err != nil {
				return "", "", fmt.Errorf("credentials secret unavailable")
			}
			username, password := string(secret.Data[usernameKey]), string(secret.Data[passwordKey])
			if username == "" || password == "" {
				return "", "", fmt.Errorf("credentials secret is incomplete")
			}
			return username, password, nil
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, _, err := provider(ctx); err != nil {
			return nil, err
		}
		setupLog.Info("using reloadable Grafana credentials from secret", "secret", secretName, "namespace", secretNamespace)
		return grafana.NewClientWithCredentialProvider(grafanaURL, provider), nil
	}

	return nil, fmt.Errorf("no Grafana credentials configured: set GRAFANA_ADMIN_USER/GRAFANA_ADMIN_PASS or GRAFANA_CREDENTIALS_SECRET")
}
