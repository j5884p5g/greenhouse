// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company and Greenhouse contributors
// SPDX-License-Identifier: Apache-2.0

package fixtures

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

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
