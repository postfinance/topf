#!/usr/bin/env bash
# healthcheckProvider for the e2e tests: waits until all CoreDNS replicas are
# available. Called as: healthcheck.sh healthcheck <clusterName> <nodeName>
# Needs KUBECONFIG; appends its arguments to HEALTHCHECK_LOG.
set -euo pipefail

echo "$*" >> "$HEALTHCHECK_LOG"

# retry: the API server may be briefly unreachable after a node reboot
until kubectl -n kube-system rollout status deployment/coredns --timeout=30s >&2; do
  if ((SECONDS >= ${TIMEOUT:-300})); then
    echo "CoreDNS still not fully available" >&2
    exit 1
  fi
  sleep 5
done
