// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company and Greenhouse contributors
// SPDX-License-Identifier: Apache-2.0

package shared

import (
	"context"

	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	greenhousev1alpha1 "github.com/cloudoperators/greenhouse/api/v1alpha1"
)

// PrepareOCIPodInfoPluginDefinition returns a PluginDefinition pointing at the podinfo chart via the local ZOT mirror URL.
func PrepareOCIPodInfoPluginDefinition(name, namespace string) *greenhousev1alpha1.PluginDefinition {
	return &greenhousev1alpha1.PluginDefinition{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
		},
		Spec: greenhousev1alpha1.PluginDefinitionSpec{
			Description: "podinfo for OCI replication e2e",
			Version:     "6.7.1",
			HelmChart: &greenhousev1alpha1.HelmChartReference{
				Name:       "podinfo",
				Repository: "oci://registry:5000/greenhouse-ghcr-io-mirror/stefanprodan/charts",
				Version:    "6.7.1",
			},
		},
	}
}

// CreateMirrorConfigMap creates or updates the OCI registry mirror ConfigMap in the given namespace
// with the standard local ZOT mirror configuration used in e2e tests.
func CreateMirrorConfigMap(ctx context.Context, adminClient client.Client, namespace string) {
	mirrorCM := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "oci-replication-config",
			Namespace: namespace,
		},
	}
	_, err := controllerutil.CreateOrUpdate(ctx, adminClient, mirrorCM, func() error {
		mirrorCM.Data = map[string]string{
			"containerRegistryConfig": `primaryMirror: "registry:5000"
insecure: true
registryMirrors:
  ghcr.io:
    baseDomain: "registry:5000"
    subPath: "greenhouse-ghcr-io-mirror"`,
		}
		return nil
	})
	Expect(err).ToNot(HaveOccurred(), "there should be no error creating the mirror ConfigMap")
}
