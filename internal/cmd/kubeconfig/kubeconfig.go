// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

// Package kubeconfig contains the logic to generate a valid kubeconfig file
package kubeconfig

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/postfinance/topf/internal/topf"
	"github.com/siderolabs/talos/pkg/machinery/config/generate/secrets"
	"k8s.io/client-go/tools/clientcmd/api"
)

// DefaultUser is the default user (CN) of the client certificate.
const DefaultUser = "topf"

// DefaultGroup is the default group (O) of the client certificate, granting
// full admin access.
const DefaultGroup = "system:masters"

// DefaultValidity is the default validity of the client certificate.
const DefaultValidity = 12 * time.Hour

// Generate creates a kubeconfig with a client certificate for the given user
// and groups using the topf runtime
func Generate(t topf.Topf, user string, groups []string, validity time.Duration) (*api.Config, error) {
	if user == "" {
		return nil, errors.New("user must not be empty")
	}

	groups = slices.DeleteFunc(slices.Clone(groups), func(g string) bool { return g == "" })

	secretsBundle, err := t.Secrets()
	if err != nil {
		return nil, err
	}
	// Generate client certificate
	clientCert, clientKey, err := generateClientCertificate(secretsBundle, user, groups, validity)
	if err != nil {
		return nil, fmt.Errorf("failed to generate client certificate: %w", err)
	}

	clusterName := t.Config().ClusterName

	contextName := user + "@" + clusterName

	// Generate kubeconfig
	kubeconfig := &api.Config{
		APIVersion:     "v1",
		Kind:           "Config",
		CurrentContext: contextName,
		Clusters: map[string]*api.Cluster{
			clusterName: {
				Server:                   t.Config().ClusterEndpoint.String(),
				CertificateAuthorityData: secretsBundle.Certs.K8s.Crt,
			},
		},
		Contexts: map[string]*api.Context{
			contextName: {
				Cluster:  clusterName,
				AuthInfo: contextName,
			},
		},
		AuthInfos: map[string]*api.AuthInfo{
			contextName: {
				ClientCertificateData: clientCert,
				ClientKeyData:         clientKey,
			},
		},
	}

	return kubeconfig, nil
}

// generateClientCertificate creates a new client certificate signed by the Kubernetes CA
func generateClientCertificate(secretsBundle *secrets.Bundle, user string, groups []string, validity time.Duration) ([]byte, []byte, error) {
	// Generate EC private key
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate private key: %w", err)
	}

	// Create certificate template
	template := x509.Certificate{
		Subject: pkix.Name{
			CommonName:   user,
			Organization: groups,
		},
		// skew into the past so the cert is valid even with some time
		// drift between the talos node and the machine running topf
		NotBefore:             time.Now().Add(-time.Minute),
		NotAfter:              time.Now().Add(validity),
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
	}

	// Parse the Kubernetes CA certificate and key
	caCertBlock, _ := pem.Decode(secretsBundle.Certs.K8s.Crt)
	if caCertBlock == nil {
		return nil, nil, errors.New("failed to decode CA certificate")
	}

	caCert, err := x509.ParseCertificate(caCertBlock.Bytes)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse CA certificate: %w", err)
	}

	caKeyBlock, _ := pem.Decode(secretsBundle.Certs.K8s.Key)
	if caKeyBlock == nil {
		return nil, nil, errors.New("failed to decode CA private key")
	}

	var signer crypto.Signer

	switch caKeyBlock.Type {
	case "RSA PRIVATE KEY":
		signer, err = x509.ParsePKCS1PrivateKey(caKeyBlock.Bytes)
	case "EC PRIVATE KEY":
		signer, err = x509.ParseECPrivateKey(caKeyBlock.Bytes)
	default:
		return nil, nil, fmt.Errorf("unsupported key type: %s", caKeyBlock.Type)
	}

	if err != nil {
		return nil, nil, err
	}

	// Create the certificate
	certDER, err := x509.CreateCertificate(rand.Reader, &template, caCert, &privateKey.PublicKey, signer)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create certificate: %w", err)
	}

	// Encode certificate to PEM
	certPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: certDER,
	})

	// Encode private key to PEM
	keyDER, err := x509.MarshalECPrivateKey(privateKey)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal private key: %w", err)
	}

	keyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "EC PRIVATE KEY",
		Bytes: keyDER,
	})

	return certPEM, keyPEM, nil
}
