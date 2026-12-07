{{- /* TestPatchLayers: rendered from node data, only on nodes that have it */ -}}
{{- with index .Node.Data "backlog" }}
machine:
  sysctls:
    net.core.netdev_max_backlog: "{{ . }}"
{{- end }}
