package controllermanifest

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/distr-sh/distr/internal/types"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/yaml"
)

func render(g *WithT, dt types.DeploymentTargetFull, data map[string]any) string {
	tmpl, err := getTemplate(dt)
	g.Expect(err).NotTo(HaveOccurred())
	var buf bytes.Buffer
	g.Expect(tmpl.Execute(&buf, data)).To(Succeed())
	return buf.String()
}

func currentTarget(deploymentType types.DeploymentType, legacy bool) types.DeploymentTargetFull {
	return types.DeploymentTargetFull{
		DeploymentTarget: types.DeploymentTarget{Type: deploymentType, LegacyControllerName: legacy},
		ControllerVersion: types.ControllerVersion{
			Name:                 "1.2.3",
			ManifestFileRevision: types.CurrentManifestFileRevision,
			ComposeFileRevision:  types.CurrentComposeFileRevision,
		},
	}
}

func templateData(dt types.DeploymentTargetFull) map[string]any {
	return map[string]any{
		"controllerName":            controllerName(dt),
		"controllerDockerConfig":    "e30=",
		"controllerImageRepository": "registry.example.com/mirror",
		"controllerVersion":         dt.ControllerVersion.Name,
		"targetSecret":              "secret",
		"targetNamespace":           "default",
	}
}

func renderKubernetesManifest(g *WithT, legacy bool, scope types.DeploymentTargetScope) string {
	dt := currentTarget(types.DeploymentTypeKubernetes, legacy)
	data := templateData(dt)
	data["targetScope"] = scope
	return render(g, dt, data)
}

func TestCurrentKubernetesManifestKeepsAgentNamesOfLegacyTargets(t *testing.T) {
	g := NewWithT(t)
	for _, scope := range []types.DeploymentTargetScope{
		types.DeploymentTargetScopeCluster, types.DeploymentTargetScopeNamespace,
	} {
		legacy := renderKubernetesManifest(g, true, scope)
		g.Expect(legacy).To(ContainSubstring("name: distr-agent\n"))
		g.Expect(legacy).To(ContainSubstring(`DISTR_CONTROLLER_NAME: "agent"`))
		g.Expect(legacy).NotTo(ContainSubstring("distr-controller"))

		current := renderKubernetesManifest(g, false, scope)
		g.Expect(current).To(ContainSubstring("name: distr-controller\n"))
		g.Expect(current).To(ContainSubstring(`DISTR_CONTROLLER_NAME: "controller"`))
		g.Expect(current).NotTo(ContainSubstring("distr-agent"))
	}
}

func TestCurrentManifestsPullControllerImagesFromRepository(t *testing.T) {
	g := NewWithT(t)

	kubernetes := renderKubernetesManifest(g, false, types.DeploymentTargetScopeCluster)
	g.Expect(kubernetes).To(ContainSubstring(`image: "registry.example.com/mirror/kubernetes-controller:1.2.3"`))

	dt := currentTarget(types.DeploymentTypeDocker, false)
	docker := render(g, dt, templateData(dt))
	g.Expect(docker).To(ContainSubstring(`image: 'registry.example.com/mirror/docker-controller:1.2.3'`))
	g.Expect(docker).To(ContainSubstring(`image: 'registry.example.com/mirror/docker-autoheal:1.2.3'`))
}

func TestImageRepositoryOnDomainKeepsPathOfConfiguredRepository(t *testing.T) {
	g := NewWithT(t)
	g.Expect(imageRepositoryOnDomain("registry.distr.sh:5000/distr-sh/distr", "registry.vendor.com")).
		To(Equal("registry.vendor.com/distr-sh/distr"))
	g.Expect(imageRepositoryOnDomain("localhost:5000", "registry.vendor.com")).To(Equal("registry.vendor.com"))
}

func TestKubernetesManifestRendersPodScheduling(t *testing.T) {
	g := NewWithT(t)
	dt := currentTarget(types.DeploymentTypeKubernetes, false)
	data := templateData(dt)
	data["targetScope"] = types.DeploymentTargetScopeNamespace
	annotations := map[string]string{
		"example.com/do-not-disrupt": "true",
		"example.com/note":           "a: \"quoted\" # value",
	}
	nodeSelector := map[string]string{"example.com/pool": "system"}
	tolerations := []types.DeploymentTargetToleration{
		{Key: "CriticalAddonsOnly", Operator: "Exists", Effect: "NoSchedule"},
		{Key: "example.com/dedicated", Value: "yes"},
	}
	g.Expect(setJSON(data, "podAnnotations", annotations)).To(Succeed())
	g.Expect(setJSON(data, "nodeSelector", nodeSelector)).To(Succeed())
	g.Expect(setJSON(data, "tolerations", tolerations)).To(Succeed())

	var deployment *appsv1.Deployment
	decoder := yaml.NewYAMLOrJSONDecoder(bytes.NewBufferString(render(g, dt, data)), 4096)
	for {
		var object appsv1.Deployment
		if err := decoder.Decode(&object); errors.Is(err, io.EOF) {
			break
		} else {
			g.Expect(err).NotTo(HaveOccurred())
		}
		if object.Kind == "Deployment" {
			deployment = &object
		}
	}
	g.Expect(deployment).NotTo(BeNil())
	g.Expect(deployment.Spec.Template.Annotations).To(Equal(annotations))
	g.Expect(deployment.Spec.Template.Spec.NodeSelector).To(Equal(nodeSelector))
	g.Expect(deployment.Spec.Template.Spec.Tolerations).To(Equal([]corev1.Toleration{
		{Key: "CriticalAddonsOnly", Operator: corev1.TolerationOpExists, Effect: corev1.TaintEffectNoSchedule},
		{Key: "example.com/dedicated", Value: "yes"},
	}))
	g.Expect(deployment.Spec.Template.Labels).To(HaveKeyWithValue("app", "distr-controller"))
}

func TestKubernetesManifestRendersControllerResources(t *testing.T) {
	g := NewWithT(t)
	dt := currentTarget(types.DeploymentTypeKubernetes, false)

	// Without targetResources the template falls back to the built-in default.
	fallback := render(g, dt, templateData(dt))
	g.Expect(fallback).To(ContainSubstring(`memory: "256Mi"`))
	g.Expect(fallback).To(ContainSubstring(`cpu: "500m"`))

	// A resources value, whether set on the target or inherited from the organization default,
	// is rendered into the controller Deployment.
	data := templateData(dt)
	data["targetResources"] = &types.DeploymentTargetResources{
		CPURequest:    "100m",
		MemoryRequest: "512Mi",
		CPULimit:      "1",
		MemoryLimit:   "1Gi",
	}
	custom := render(g, dt, data)
	g.Expect(custom).To(ContainSubstring(`memory: "1Gi"`))
	g.Expect(custom).To(ContainSubstring(`cpu: "1"`))
	g.Expect(custom).To(ContainSubstring(`memory: "512Mi"`))
	g.Expect(custom).To(ContainSubstring(`cpu: "100m"`))
	g.Expect(custom).NotTo(ContainSubstring(`cpu: "500m"`))
}

func TestOrganizationDefaultControllerResources(t *testing.T) {
	orgDefault := &types.DeploymentTargetResources{
		CPURequest: "200m", MemoryRequest: "300Mi", CPULimit: "2", MemoryLimit: "2Gi",
	}
	targetOwn := &types.DeploymentTargetResources{
		CPURequest: "100m", MemoryRequest: "128Mi", CPULimit: "1", MemoryLimit: "1Gi",
	}
	org := types.OrganizationWithBranding{Organization: types.Organization{DefaultControllerResources: orgDefault}}

	tests := []struct {
		name   string
		typ    types.DeploymentType
		target *types.DeploymentTargetResources
		org    types.OrganizationWithBranding
		want   *types.DeploymentTargetResources
	}{
		{"kubernetes target inherits org default", types.DeploymentTypeKubernetes, nil, org, orgDefault},
		{"target resources win over org default", types.DeploymentTypeKubernetes, targetOwn, org, targetOwn},
		{"docker target ignores org default", types.DeploymentTypeDocker, nil, org, nil},
		{
			"no org default and no target resources", types.DeploymentTypeKubernetes, nil,
			types.OrganizationWithBranding{},
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			dt := currentTarget(tt.typ, false)
			dt.Resources = tt.target
			g.Expect(controllerResources(dt, tt.org)).To(Equal(tt.want))
		})
	}
}
