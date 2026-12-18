# Schematic IDs Command

The `schematic-ids` command prints the [schematic](../talos-image.md#schematics) IDs of the nodes, one per line, deduplicated and sorted. Schematic files (`@schematic.yaml`) are resolved to their ID. Only the IDs go to stdout, so the output can be used in scripts, e.g. to download an image from the [image factory](https://docs.siderolabs.com/talos/v1.15/learn-more/image-factory).

It doesn't connect to the nodes. With [`--nodes-filter`](global-flags.md), it only prints the IDs of the matching nodes. With [`--submit-to-factory`](global-flags.md), it also [registers](../talos-image.md#register-new-schematics) the schematics with the image factory.

## Example Usage

```console
$ topf schematic-ids
376567988ad370138ad8b2698212367b8edcb69b5fd68c80be1f2ec7d603b4ba
ce4c980550dd2ab1b17bbf2b08801c7eb59418eafe8f279833297925d67c7515
```

```bash
# Register new or changed schematics with the image factory
topf schematic-ids --submit-to-factory

# Download the ISO for the GPU nodes, which have their own schematic
ID=$(topf schematic-ids --nodes-filter '^gpu-')
curl -Lo metal-amd64.iso "https://factory.talos.dev/image/${ID}/v1.15.0/metal-amd64.iso"
```
