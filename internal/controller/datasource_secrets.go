package controller

import (
	"context"
	"fmt"
	"unicode/utf8"

	api "github.com/mniedba/grafana-provisioner-operator/api/v1alpha1"
	"github.com/mniedba/grafana-provisioner-operator/pkg/grafana"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

const datasourceSecretIndex = "grafanadatasource.secretName"

type datasourceSecretRevision struct {
	UID             types.UID
	ResourceVersion string
}

func datasourceSyncHash(spec api.GrafanaDatasourceSpec, revisions map[string]datasourceSecretRevision) (string, error) {
	if len(revisions) == 0 {
		return ComputeHash(spec)
	}
	// Never hash resolved credentials into readable CR status. A Secret update
	// changes ResourceVersion; a delete/recreate also changes UID.
	return ComputeHash(struct {
		Spec      api.GrafanaDatasourceSpec
		Revisions map[string]datasourceSecretRevision
	}{spec, revisions})
}

func (r *GrafanaDatasourceReconciler) resolveDatasourceSecrets(ctx context.Context, ds *api.GrafanaDatasource, req *grafana.CreateDatasourceRequest) (map[string]datasourceSecretRevision, error) {
	secrets := make(map[string]*corev1.Secret)
	revisions := make(map[string]datasourceSecretRevision)
	read := func(ref api.SecretKeyRef) (string, error) {
		if ref.Name == "" || ref.Key == "" {
			return "", fmt.Errorf("datasource secretKeyRef requires a name and key")
		}
		s := secrets[ref.Name]
		if s == nil {
			s = &corev1.Secret{}
			if err := r.Get(ctx, types.NamespacedName{Namespace: ds.Namespace, Name: ref.Name}, s); err != nil {
				return "", fmt.Errorf("cannot read datasource Secret %q in its namespace", ref.Name)
			}
			secrets[ref.Name] = s
			revisions[ref.Name] = datasourceSecretRevision{s.UID, s.ResourceVersion}
		}
		value, ok := s.Data[ref.Key]
		if !ok {
			return "", fmt.Errorf("key %q is missing from datasource Secret %q", ref.Key, ref.Name)
		}
		if !utf8.Valid(value) {
			return "", fmt.Errorf("key %q in datasource Secret %q must contain UTF-8 text", ref.Key, ref.Name)
		}
		return string(value), nil
	}

	if source := ds.Spec.BasicAuthUserFrom; source != nil {
		value, err := read(source.SecretKeyRef)
		if err != nil {
			return nil, err
		}
		req.BasicAuthUser = value
	}

	fields := ds.Spec.SecureJSONDataFrom
	if len(fields) != 0 && req.SecureJSONData == nil {
		req.SecureJSONData = make(map[string]interface{}, len(fields))
	}
	seen := make(map[string]bool, len(fields))
	for _, field := range fields {
		if field.TargetField == "" || seen[field.TargetField] {
			return nil, fmt.Errorf("datasource secureJsonDataFrom requires unique nonempty targetField values")
		}
		seen[field.TargetField] = true
		value, err := read(field.SecretKeyRef)
		if err != nil {
			return nil, err
		}
		req.SecureJSONData[field.TargetField] = value
	}
	return revisions, nil
}

func datasourceSecretNames(obj client.Object) []string {
	ds := obj.(*api.GrafanaDatasource)
	names := make([]string, 0, 1+len(ds.Spec.SecureJSONDataFrom))
	seen := make(map[string]bool, cap(names))
	add := func(name string) {
		if name != "" && !seen[name] {
			names = append(names, name)
			seen[name] = true
		}
	}
	if ds.Spec.BasicAuthUserFrom != nil {
		add(ds.Spec.BasicAuthUserFrom.SecretKeyRef.Name)
	}
	for _, field := range ds.Spec.SecureJSONDataFrom {
		add(field.SecretKeyRef.Name)
	}
	return names
}

func datasourcesReferencingSecret(ctx context.Context, indexedReader client.Reader, obj client.Object) []reconcile.Request {
	var datasources api.GrafanaDatasourceList
	if err := indexedReader.List(ctx, &datasources, client.InNamespace(obj.GetNamespace()), client.MatchingFields{datasourceSecretIndex: obj.GetName()}); err != nil {
		log.FromContext(ctx).Error(err, "cannot find datasources referencing a changed Secret")
		return nil
	}
	requests := make([]reconcile.Request, 0, len(datasources.Items))
	for _, ds := range datasources.Items {
		requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(&ds)})
	}
	return requests
}
