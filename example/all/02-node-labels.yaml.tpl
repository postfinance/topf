apiVersion: v1alpha1
kind: KubeNodeConfig
labels:
  topology.kubernetes.io/region: {{ .Data.region }}
