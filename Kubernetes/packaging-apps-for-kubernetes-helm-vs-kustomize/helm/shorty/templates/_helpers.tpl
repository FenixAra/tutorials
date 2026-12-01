{{- define "shorty.labels" -}}
app.kubernetes.io/name: shorty
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}
