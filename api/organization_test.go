package api

import (
	"testing"

	. "github.com/onsi/gomega"
)

func TestValidateDefaultControllerResources(t *testing.T) {
	valid := func() *DeploymentTargetResources {
		return &DeploymentTargetResources{CPURequest: "100m", MemoryRequest: "128Mi", CPULimit: "1", MemoryLimit: "1Gi"}
	}
	tests := []struct {
		name    string
		mutate  func(r *DeploymentTargetResources)
		wantErr string
	}{
		{"valid", func(r *DeploymentTargetResources) {}, ""},
		{"equal request and limit", func(r *DeploymentTargetResources) { r.CPURequest = "1" }, ""},
		{"unparseable cpu", func(r *DeploymentTargetResources) { r.CPULimit = "lots" }, "CPU limit"},
		{"empty memory request", func(r *DeploymentTargetResources) { r.MemoryRequest = "" }, "memory request"},
		{"cpu request above limit", func(r *DeploymentTargetResources) { r.CPURequest = "2" }, "CPU request must not exceed"},
		{
			"memory request above limit", func(r *DeploymentTargetResources) { r.MemoryRequest = "2Gi" },
			"memory request must not exceed",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			res := valid()
			tt.mutate(res)
			err := (&UpdateOrganizationRequest{DefaultControllerResources: res}).ValidateDefaultControllerResources()
			if tt.wantErr == "" {
				g.Expect(err).NotTo(HaveOccurred())
			} else {
				g.Expect(err).To(MatchError(ContainSubstring(tt.wantErr)))
			}
		})
	}
	g := NewWithT(t)
	g.Expect((&UpdateOrganizationRequest{}).ValidateDefaultControllerResources()).To(Succeed())
}
