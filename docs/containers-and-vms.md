# Containers & VMs

Talos 1.15 runs [containers](#containers) and [virtual machines](#virtual-machines) itself, declared in the machine config. They work on any node, with or without Kubernetes; a VM host often runs [without Kubernetes](nodes-without-kubernetes.md). With TOPF, they are [patches](configuration-model.md). See [What's New in Talos 1.15](https://docs.siderolabs.com/talos/v1.15/getting-started/what's-new-in-talos) for the background.

The examples need Talos 1.15 on the node. While a node may still run an older version, e.g. during the upgrade, wrap them in a [template](templates.md) that checks its version, as in [Upgrade Talos](upgrading-talos.md#if-the-config-format-changes).

## Where the patches go

Containers and VMs usually belong on specific nodes, not on all of them. Two [patch folders](configuration-model.md#merge-order) fit:

- **`class/<class>/`** for what several nodes share, e.g. the host setup of all VM hosts. List the class in their `classes`.
- **`node/<host>/`** for what runs on one node, e.g. a container or a VM.

```text
class/
└── vmhost/
    └── host.yaml        # EtcFileConfig, storage pool, content library
node/
└── vmhost1/
    ├── hello.yaml       # ContainerConfig
    └── vm-test.yaml     # VirtualMachineConfig
```

## Containers

A [`ContainerConfig`](https://docs.siderolabs.com/talos/v1.15/reference/configuration/container/containerconfig) runs a container on the node, with or without Kubernetes. Talos pulls the image and starts it without a reboot, restarts it when it stops, and starts it again after a reboot. Removing the document stops it.

```yaml
# node/vmhost1/hello.yaml
apiVersion: v1alpha1
kind: ContainerConfig
name: hello
image: docker.io/library/busybox:1.37
entrypoint: ["sh", "-c"]
args:
  - echo "hello from $(hostname)" > /www/index.html && exec httpd -f -p 8080 -h /www
network:
  mode: host
mounts:
  - tmpfs:
      destination: /www
      size: 1MiB
```

The defaults are strict: no network, a read-only root filesystem and no capabilities. Most images need some of that opened up, as in the example with `network.mode` and a `tmpfs` mount, or with `security.capabilities.add`.

Status and logs:

```bash
talosctl -n <node> get containerstatus
talosctl -n <node> logs --namespace taloscontainers <name>
```

## Virtual Machines

Talos runs VMs with libvirt. The Talos Hypervisor guides show every step: [prepare the host](https://docs.siderolabs.com/hypervisor/getting-started/install-a-hypervisor-host), [create a storage pool](https://docs.siderolabs.com/hypervisor/storage/create-a-storage-pool), [upload images](https://docs.siderolabs.com/hypervisor/storage/upload-and-manage-images), [configure a VM](https://docs.siderolabs.com/hypervisor/virtual-machines/create-and-configure-a-virtual-machine) and [access its console](https://docs.siderolabs.com/hypervisor/virtual-machines/access-the-virtual-machine-console). With TOPF:

- The documents from the guides go into [patch files](#where-the-patches-go), and `topf apply` rolls them out, instead of `talosctl patch machineconfig`.
- The `siderolabs/libvirtd` extension goes into the [schematic](talos-image.md#schematics) of the VM hosts, and `topf upgrade` installs it. A node-level `schematicId` keeps it off the other nodes:

    ```yaml
    # topf.yaml
    nodes:
      - host: vmhost1
        ip: 10.0.0.21
        role: worker
        classes: [vmhost]
        schematicId: "@schematic-vmhost.yaml"
    ```

- Apply the two `EtcFileConfig` documents from the host guide before the extension, or together with it. Without them, the libvirt services wait forever, Talos doesn't finish booting, and `topf upgrade` stops with "node didn't stabilize".
- Images are uploaded with `talosctl` 1.15 (`talosctl hypervisor content-library upload`), not through the machine config.

On a node that also runs Kubernetes, Kubernetes doesn't know about the memory of the VMs and containers. Split it with a [`WorkloadResourceConfig`](https://docs.siderolabs.com/talos/v1.15/configure-your-talos-cluster/system-configuration/workload-memory).
