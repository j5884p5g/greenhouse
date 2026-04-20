// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company and Greenhouse contributors
// SPDX-License-Identifier: Apache-2.0

//go:build ocireplicationE2E

package ocireplication

import (
	"context"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	greenhouseapis "github.com/cloudoperators/greenhouse/api"
	greenhousev1alpha1 "github.com/cloudoperators/greenhouse/api/v1alpha1"
	"github.com/cloudoperators/greenhouse/e2e/ocireplication/scenarios"
	"github.com/cloudoperators/greenhouse/e2e/shared"
	"github.com/cloudoperators/greenhouse/internal/clientutil"
	"github.com/cloudoperators/greenhouse/internal/test"
)

const remoteClusterName = "remote-oci-cluster"

var (
	env           *shared.TestEnv
	ctx           context.Context
	adminClient   client.Client
	remoteClient  client.Client
	testStartTime time.Time
	team          *greenhousev1alpha1.Team
)

func TestE2e(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "OCI Replication E2E Suite")
}

var _ = BeforeSuite(func() {
	logf.SetLogger(zap.New(zap.WriteTo(GinkgoWriter), zap.UseDevMode(true)))
	ctx = context.Background()
	env = shared.NewExecutionEnv()

	var err error
	adminClient, err = clientutil.NewK8sClientFromRestClientGetter(env.AdminRestClientGetter)
	Expect(err).ToNot(HaveOccurred(), "there should be no error creating the admin client")
	remoteClient, err = clientutil.NewK8sClientFromRestClientGetter(env.RemoteRestClientGetter)
	Expect(err).ToNot(HaveOccurred(), "there should be no error creating the remote client")

	env = env.WithOrganization(ctx, adminClient, "./testdata/organization.yaml")

	By("creating mirror ConfigMap in org namespace")
	mirrorCM := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "oci-replication-config",
			Namespace: env.TestNamespace,
		},
	}
	_, err = controllerutil.CreateOrUpdate(ctx, adminClient, mirrorCM, func() error {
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
	Expect(err).ToNot(HaveOccurred(), "there should be no error creating or updating the mirror ConfigMap")

	team = test.NewTeam(ctx, "oci-replication-e2e-team", env.TestNamespace, test.WithTeamLabel(greenhouseapis.LabelKeySupportGroup, "true"))
	err = adminClient.Create(ctx, team)
	Expect(client.IgnoreAlreadyExists(err)).ToNot(HaveOccurred(), "there should be no error creating a Team")

	testStartTime = time.Now().UTC()
})

var _ = AfterSuite(func() {
	shared.OffBoardRemoteCluster(ctx, adminClient, remoteClient, testStartTime, remoteClusterName, env.TestNamespace)
	test.EventuallyDeleted(ctx, adminClient, team)
	env.GenerateGreenhouseControllerLogs(ctx, testStartTime)
	env.GenerateFluxControllerLogs(ctx, "helm-controller", testStartTime)
})

var _ = Describe("OCI Replication E2E", Ordered, func() {
	It("should onboard remote cluster", func() {
		shared.OnboardRemoteCluster(ctx, adminClient, env.RemoteKubeConfigBytes, remoteClusterName, env.TestNamespace, team.Name)
		shared.ClusterIsReady(ctx, adminClient, remoteClusterName, env.TestNamespace)
	})

	It("should replicate helm chart to Zot mirror", func() {
		scenarios.PDChartReplication(ctx, adminClient, env)
	})

	It("should replicate container images to Zot mirror before HelmRelease", func() {
		scenarios.PluginImageReplication(ctx, adminClient, remoteClient, env, remoteClusterName)
	})

	It("should fail chart replication for non-existent chart version", func() {
		scenarios.PDChartReplicationFailure(ctx, adminClient, env)
	})

	It("should block HelmRelease creation when image replication fails", func() {
		scenarios.PluginImageReplicationFailure(ctx, adminClient, env, remoteClusterName)
	})
})
