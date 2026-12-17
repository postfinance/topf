# TOPF Example Cluster

A cluster with three control-plane nodes behind a virtual IP and two workers, one of them with a GPU and an extra disk. It shows every kind of patch, templates, a schematic with system extensions and encrypted secrets.

```text
.
├── topf.yaml                       # cluster, versions, nodes
├── schematic.yaml.tpl              # system extensions, used by schematicId in topf.yaml
├── .sops.yaml                      # encrypts secrets.yaml
├── all/                            # patches for all nodes
│   ├── 00-install-disk.yaml
│   ├── 01-hostname.yaml.tpl        # host from topf.yaml as hostname
│   ├── 02-node-labels.yaml.tpl     # cluster-wide data from topf.yaml
│   └── 10-registry-mirror.yaml.tpl # only if REGISTRY_MIRROR is set
├── control-plane/
│   └── 01-vip.yaml                 # virtual IP
├── worker/
│   └── 01-max-pods.yaml
├── class/
│   └── gpu/                        # nodes with the class "gpu"
│       └── 01-nvidia.yaml          # kernel modules and a taint
└── node/
    └── worker2/                    # a single node
        └── 01-storage.yaml.tpl     # extra disk, from the data of the node
```

## Try it

You need [SOPS](https://github.com/getsops/sops) and [age](https://github.com/FiloSottile/age). Nothing is applied to any machine.

1. Create a key and put its public key into `.sops.yaml`. Don't commit the key itself:

   ```bash
   age-keygen -o ~/my-cluster.agekey
   export SOPS_AGE_KEY_FILE=~/my-cluster.agekey
   ```

1. Render the machine configs to `output/`. This also generates the encrypted `secrets.yaml`:

   ```bash
   topf render
   ```

## Use it for your cluster

1. Change the IPs, the install disk, the network link of the virtual IP and the disk of `worker2` to match your machines
1. Remove what you don't need, e.g. the GPU class
1. Create the cluster. `--submit-to-factory` registers the schematics with the image factory and is only needed once:

   ```bash
   topf apply --auto-bootstrap --submit-to-factory
   ```

You can commit everything to Git, including the encrypted `secrets.yaml`. The rendered configs in `output/` contain secrets in plain text and are ignored.
