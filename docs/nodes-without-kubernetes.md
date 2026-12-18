# Nodes Without Kubernetes

Since Talos 1.15, nodes can run without Kubernetes. Such a node has no kubelet and isn't a Kubernetes node. It only runs Talos itself, and [containers and VMs](containers-and-vms.md) from its machine config, e.g. a VM host. TOPF has no setting for this: it's a [patch](configuration-model.md).

!!! note "Workers only"
    TOPF doesn't support clusters without a Kubernetes control plane yet. Only worker nodes can run without Kubernetes.

## Patch

A worker without Kubernetes has the same config as any worker, without six documents. Talos starts the kubelet only if they are there. Put the deletes into a [class](configuration-model.md#merge-order), as class patches come after `all/` and the role folder: deletes there win over patches that set e.g. kubelet options for all nodes.

```yaml
# class/bare/00-no-kubernetes.yaml
apiVersion: v1alpha1
kind: KubeClusterConfig
$patch: delete
---
apiVersion: v1alpha1
kind: KubeNodeConfig
$patch: delete
---
apiVersion: v1alpha1
kind: KubeletConfig
$patch: delete
---
apiVersion: v1alpha1
kind: KubeNetworkConfig
$patch: delete
---
apiVersion: v1alpha1
kind: KubeAPIServerCAConfig
$patch: delete
---
apiVersion: v1alpha1
kind: KubePrismConfig
$patch: delete
```

```yaml
# topf.yaml
nodes:
  - host: vmhost1
    ip: 10.0.0.21
    role: worker
    classes: [bare]
```

A later patch that sets one of these documents creates it again, so keep the class last for those nodes.

## Talos API certificate

A worker gets the certificate of its Talos API from the control-plane nodes, and finds them via the [discovery service](https://docs.siderolabs.com/talos/v1.15/configure-your-talos-cluster/system-configuration/discovery) or the control-plane endpoint in `KubeClusterConfig`, which the patch deletes.

With discovery on, the default, nothing else is needed. With discovery off, add a [`StaticEndpointsConfig`](https://docs.siderolabs.com/talos/v1.15/reference/configuration/cluster/staticendpointsconfig) with the control-plane addresses. A template can take them from `topf.yaml`:

```yaml
# all/static-endpoints.yaml.tpl
{{ if semverCompare ">= 1.15.0-0" (.Node.RuntimeData.TalosVersion | default .TalosVersion) -}}
apiVersion: v1alpha1
kind: StaticEndpointsConfig
addresses:
{{- range .Nodes }}
{{- if eq .Role "control-plane" }}
  - {{ .IP | default .Host }}
{{- end }}
{{- end }}
{{- end }}
```

It's harmless next to discovery and on nodes with Kubernetes, so it can go into `all/`.

!!! warning
    Without discovery and without this document, the node comes up without its Talos API after the next reboot. Only wiping it helps then.

## What changes

- `topf apply` and `topf upgrade` work as usual. Talos reports the node ready without a kubelet, and `topf upgrade` skips the drain.
- Settings that Kubernetes made as a side effect are gone. E.g. the CNI enables IP forwarding, which some system extensions need, such as Tailscale. Set it with a [`SysctlConfig`](https://docs.siderolabs.com/talos/v1.15/reference/configuration/runtime/sysctlconfig):

    ```yaml
    apiVersion: v1alpha1
    kind: SysctlConfig
    params:
      net.ipv4.ip_forward: "1"
      net.ipv6.conf.all.forwarding: "1"
    ```

- Volumes for Kubernetes workloads, e.g. a `UserVolumeConfig` for a storage system in `all/`, still get created. Delete them in the class if the space is needed for something else.
