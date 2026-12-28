#!/usr/bin/env bash
# stabilizationProvider for the e2e tests: logs how many nodes are cordoned.
# Called as: stabilization.sh stabilization <clusterName> <nodeName>
# Needs KUBECONFIG; appends to HEALTHCHECK_LOG.
set -euo pipefail

# retry: the API server may be briefly unreachable after a node reboot
until nodes=$(kubectl get nodes --field-selector spec.unschedulable=true -o name); do
  if ((SECONDS >= ${TIMEOUT:-300})); then
    exit 1
  fi
  sleep 5
done

echo "$* cordoned=$(grep -c . <<< "$nodes" || true)" >> "$HEALTHCHECK_LOG"
