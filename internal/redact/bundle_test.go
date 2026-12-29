// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package redact

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"

	talosconfig "github.com/siderolabs/talos/pkg/machinery/config"
	"github.com/siderolabs/talos/pkg/machinery/config/generate"
	"github.com/siderolabs/talos/pkg/machinery/config/generate/secrets"
	"github.com/siderolabs/talos/pkg/machinery/config/machine"
)

// TestSecretsBundle checks that Talos redacts all secrets of the bundle.
func TestSecretsBundle(t *testing.T) {
	for _, version := range []string{"v1.13", "v1.14", "v1.15"} {
		contract, err := talosconfig.ParseContractFromVersion(version)
		if err != nil {
			t.Fatal(err)
		}

		bundle, err := secrets.NewBundle(secrets.NewFixedClock(time.Now()), contract)
		if err != nil {
			t.Fatal(err)
		}

		input, err := generate.NewInput("test", "https://1.2.3.4:6443", "1.36.0",
			generate.WithSecretsBundle(bundle), generate.WithVersionContract(contract))
		if err != nil {
			t.Fatal(err)
		}

		for _, role := range []machine.Type{machine.TypeControlPlane, machine.TypeWorker} {
			t.Run(version+" "+role.String(), func(t *testing.T) {
				cfg, err := input.Config(role)
				if err != nil {
					t.Fatal(err)
				}

				diff, err := New().Diff(emptyConfig(t), cfg)
				if err != nil {
					t.Fatal(err)
				}

				for name, secret := range map[string]string{
					"etcd key":            string(bundle.Certs.Etcd.Key),
					"k8s key":             string(bundle.Certs.K8s.Key),
					"aggregator key":      string(bundle.Certs.K8sAggregator.Key),
					"service account key": string(bundle.Certs.K8sServiceAccount.Key),
					"os key":              string(bundle.Certs.OS.Key),
					"bootstrap token":     bundle.Secrets.BootstrapToken,
					"aescbc secret":       bundle.Secrets.AESCBCEncryptionSecret,
					"secretbox secret":    bundle.Secrets.SecretboxEncryptionSecret,
					"trustd token":        bundle.TrustdInfo.Token,
					"cluster secret":      bundle.Cluster.Secret,
				} {
					if secret == "" {
						continue
					}

					// a PEM key is indented in the diff, so look for its second line
					line := secret
					if lines := strings.Split(secret, "\n"); len(lines) > 1 {
						line = lines[1]
					}

					if strings.Contains(diff, line) || strings.Contains(diff, base64.StdEncoding.EncodeToString([]byte(secret))) {
						t.Errorf("%s is not redacted", name)
					}
				}

				if crt := base64.StdEncoding.EncodeToString(bundle.Certs.OS.Crt); role == machine.TypeControlPlane && !strings.Contains(diff, crt) {
					t.Error("the public OS certificate is redacted")
				}
			})
		}
	}
}
