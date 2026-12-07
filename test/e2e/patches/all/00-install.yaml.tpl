{{- /* Talos 1.14 moved these settings into their own documents and rejects
the old fields next to them; the previous minor only knows the old fields. */ -}}
{{ if semverCompare ">= 1.14.0-0" .Node.RuntimeData.TalosVersion -}}
---
apiVersion: v1alpha1
kind: UnattendedInstallConfig
provisioning:
    diskSelector:
        match: disk.dev_path == "/dev/vda"
    wipe: false
---
apiVersion: v1alpha1
kind: DiscoveryServiceConfig
name: default
$patch: delete
{{ else -}}
machine:
    install:
        disk: /dev/vda
cluster:
    discovery:
        enabled: false
{{ end -}}
