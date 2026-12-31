#!/usr/bin/env bash
# stabilizationProvider for the e2e tests: logs how many nodes are cordoned and
# how many are tainted as still to be upgraded.
# Called as: stabilization.sh stabilization <clusterName> <nodeName>
# Needs KUBECONFIG; appends to HEALTHCHECK_LOG.
set -euo pipefail

# retry: the API server may be briefly unreachable after a node reboot
until nodes=$(kubectl get nodes -o jsonpath='{range .items[*]}{.spec.unschedulable} {.spec.taints[*].key}{"\n"}{end}'); do
  if ((SECONDS >= ${TIMEOUT:-300})); then
    exit 1
  fi
  sleep 5
done

cordoned=$(grep -c '^true' <<< "$nodes" || true)
pending=$(grep -c 'topf/upgrade-pending' <<< "$nodes" || true)

echo "$* cordoned=$cordoned pending=$pending" >> "$HEALTHCHECK_LOG"
