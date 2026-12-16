# Coming from talhelper

[talhelper](https://github.com/budimanjojo/talhelper) is a config generator: it produces full machine configuration files that you then apply with `talosctl`. TOPF uses the Talos Go libraries directly to generate configs and interact with nodes in a single tool, without intermediate files.

## Differences

|                         | talhelper                          | TOPF                                |
| ----------------------- | ---------------------------------- | ----------------------------------- |
| Config file             | `talconfig.yaml`                   | `topf.yaml`                         |
| Patches                 | Inline in config or separate files | Separate files in `all/`, `<role>/`, `class/<class>/`, `node/<host>/` |
| Patch format            | Strategic merge + JSON patches (RFC 6902) | Strategic merge only (with `$patch: delete` support). JSON patches are [deprecated since Talos v1.12](https://www.talos.dev/v1.12/talos-guides/configuration/patching/#json-patches) and incompatible with multi-document configs |
| Templating              | envsubst                           | [Go templates](templates.md) with conditionals, loops and per-node data |
| Secrets                 | `talenv.sops.yaml` + envsubst      | SOPS-encrypted fields directly in `topf.yaml`, or [vals](https://github.com/helmfile/vals) references (`ref+<provider>://`) |
| Apply / Upgrade / Reset | Via `talosctl`                     | Built-in                            |
| Node filtering          | No                                 | Yes (`--nodes-filter`)              |

## Migration

An [AI skill](skills.md) can do most of these steps for you.

### Step 1: Create `topf.yaml`

Translate your `talconfig.yaml` node definitions into `topf.yaml`:

**Before** (`talconfig.yaml`):

```yaml
clusterName: mycluster
endpoint: https://192.168.1.100:6443
kubernetesVersion: v1.32.8
nodes:
  - hostname: node-01
    ipAddress: 192.168.1.1
    installDisk: /dev/nvme0n1
    controlPlane: true
    networkInterfaces:
      - interface: eno1
        dhcp: true
        vip:
          ip: 192.168.1.100
  - hostname: node-02
    ipAddress: 192.168.1.2
    controlPlane: false
```

**After** (`topf.yaml`):

```yaml
clusterName: mycluster
clusterEndpoint: https://192.168.1.100:6443
kubernetesVersion: v1.32.8
nodes:
  - host: node-01
    ip: 192.168.1.1
    role: control-plane
  - host: node-02
    ip: 192.168.1.2
    role: worker
```

Note that node-specific config like `installDisk`, `networkInterfaces`, and `vip` moves into patch files (see below).

### Step 2: Extract patches into files

Inline patches from `talconfig.yaml` become separate files.

**Before** (inline in `talconfig.yaml`):

```yaml
patches:
  - |-
    cluster:
      proxy:
        disabled: true
      discovery:
        enabled: true
controlPlane:
  patches:
    - |-
      ...
```

**After** (separate files):

```text
all/01-cluster-config.yaml              # global patches
control-plane/01-vip.yaml              # control-plane patches
worker/10-kubelet.yaml                 # worker patches
node/node-01/01-specific.yaml          # node-specific patches
```

Each file is a standalone YAML document:

```yaml
# all/01-cluster-config.yaml
cluster:
  proxy:
    disabled: true
  discovery:
    enabled: true
```

### Step 3: Replace JSON patches with strategic merge

talhelper often uses JSON patches (RFC 6902) for removing or adding fields. TOPF uses strategic merge patches instead.

**Before** (JSON patch to remove a label):

```yaml
- op: remove
  path: /machine/nodeLabels/node.kubernetes.io~1exclude-from-external-load-balancers
```

**After** (strategic merge with `$patch: delete`):

```yaml
# control-plane/04-remove-external-lb-exclusion.yaml
machine:
  nodeLabels:
    node.kubernetes.io/exclude-from-external-load-balancers:
      $patch: delete
```

This is cleaner and avoids the need for JSON pointer escaping (`~1` for `/`).

### Step 4: Migrate envs and templating

**Before** (talhelper uses `talenv.sops.yaml` + envsubst):

```yaml
# talenv.sops.yaml
CONTROLPLANE_ENDPOINT: ENC[AES256_GCM,data:...,type:str]

# talconfig.yaml
additionalApiServerCertSans:
  - "${CONTROLPLANE_ENDPOINT}"
```

**After** (TOPF uses SOPS-encrypted `data` fields in `topf.yaml` + Go templates):

```yaml
# topf.yaml (SOPS-encrypted)
data:
  additionalControlPlaneEndpoint: ENC[AES256_GCM,data:...,type:str]
```

```yaml
# control-plane/01-extra-SANs.yaml.tpl
cluster:
  apiServer:
    certSANs:
      - {{ .Data.additionalControlPlaneEndpoint }}
```

No separate secrets file needed — sensitive values can live directly in `topf.yaml` under `data`, encrypted with SOPS, or be referenced via [vals](https://github.com/helmfile/vals) (see [Secret Resolution](secrets.md#secrets-in-your-configuration)).

### Step 5: Migrate secrets

Move your existing Talos secrets bundle `talsecret.sops.yaml` to `secrets.yaml`. It is compatible with TOPF. Simply keep it in the same directory.

### Step 6: Apply

Instead of generating configs and applying with `talosctl`:

```bash
# Before (talhelper)
talhelper genconfig
talosctl apply-config --nodes 192.168.1.1 --file clusterconfig/mycluster-node-01.yaml

# After (TOPF)
topf apply
```

TOPF handles config generation and apply in a single step.

### Real-world example

See [this commit](https://github.com/clementnuss/k8s-gitops/commit/a63a51278a4ac0f18995cbcbfd628ef83cb51fc5) for a complete migration from talhelper to TOPF on a homelab cluster.
