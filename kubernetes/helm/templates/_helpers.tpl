{{/*
Common labels
*/}}
{{- define "grafana-provisioner.labels" -}}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ .Chart.Name }}-{{ .Chart.Version }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "grafana-provisioner.selectorLabels" -}}
app.kubernetes.io/name: {{ .Chart.Name }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Service account name
*/}}
{{- define "grafana-provisioner.serviceAccountName" -}}
{{- if .Values.serviceAccount.name }}
{{- .Values.serviceAccount.name }}
{{- else }}
{{- .Release.Name }}-grafana-provisioner
{{- end }}
{{- end }}

{{/*
Sanitize a name for use as a Kubernetes resource name (DNS-1123 subdomain).
Replaces any character outside [a-z0-9.-] (e.g. "@" in emails, spaces,
underscores) with "-" and trims leading/trailing separators.
*/}}
{{- define "grafana-provisioner.sanitize" -}}
{{- regexReplaceAll "[^a-z0-9.-]" (lower .) "-" | trunc 63 | trimAll "-" | trimAll "." }}
{{- end }}

{{/*
Credentials secret name
*/}}
{{- define "grafana-provisioner.credentialsSecretName" -}}
{{- if .Values.grafana.adminCredentialsSecret.name }}
{{- .Values.grafana.adminCredentialsSecret.name }}
{{- else }}
{{- .Release.Name }}-grafana-credentials
{{- end }}
{{- end }}

{{/* Register the final Kubernetes identity, including cross-folder collisions. */}}
{{- define "grafana-provisioner.resourceName" -}}
{{- $root := index . 0 -}}{{- $kind := index . 1 -}}{{- $name := index . 2 -}}
{{- if or (gt (len $name) 253) (not (regexMatch "^[a-z0-9]([-a-z0-9]*[a-z0-9])?([.][a-z0-9]([-a-z0-9]*[a-z0-9])?)*$" $name)) -}}
{{- fail (printf "invalid generated %s resource name %q" $kind $name) -}}{{- end -}}
{{- if not (hasKey $root "provisionerResourceNames") -}}{{- $_ := set $root "provisionerResourceNames" (dict) -}}{{- end -}}
{{- $key := printf "%s/%s" $kind $name -}}
{{- if hasKey $root.provisionerResourceNames $key -}}{{- fail (printf "duplicate generated resource identity %s; choose distinct names" $key) -}}{{- end -}}
{{- $_ := set $root.provisionerResourceNames $key true -}}{{- $name -}}
{{- end -}}

{{- define "grafana-provisioner.validateUser" -}}
{{- if not (kindIs "map" .) -}}{{- fail "each user must be an object" -}}{{- end -}}
{{- range $key, $value := . -}}
{{- if has $key (list "email" "name" "login" "password" "deletionPolicy") -}}
{{- if not (kindIs "string" $value) -}}{{- fail (printf "user %s must be a string" $key) -}}{{- end -}}
{{- else if eq $key "isGrafanaAdmin" -}}
{{- if not (kindIs "bool" $value) -}}{{- fail "user isGrafanaAdmin must be a boolean" -}}{{- end -}}
{{- else if eq $key "orgs" -}}
{{- if not (kindIs "slice" $value) -}}{{- fail "user orgs must be an array" -}}{{- end -}}
{{- range $value -}}
{{- if not (kindIs "map" .) -}}{{- fail "each user organization must be an object" -}}{{- end -}}
{{- if or (not (kindIs "string" .name)) (empty .name) -}}{{- fail "user organization name must be a nonempty string" -}}{{- end -}}
{{- if and (hasKey . "role") (not (has .role (list "Admin" "Editor" "Viewer"))) -}}{{- fail "invalid user organization role" -}}{{- end -}}
{{- end -}}
{{- else -}}{{- fail (printf "unknown user field %s" $key) -}}{{- end -}}
{{- end -}}
{{- if or (not (kindIs "string" .email)) (empty .email) -}}{{- fail "user email must be a nonempty string" -}}{{- end -}}
{{- if and (hasKey . "deletionPolicy") (not (has .deletionPolicy (list "Delete" "Retain"))) -}}{{- fail "deletionPolicy must be Delete or Retain" -}}{{- end -}}
{{- end -}}
