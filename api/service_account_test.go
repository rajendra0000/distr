package api_test

import (
	"strings"
	"testing"

	"github.com/distr-sh/distr/api"
	"github.com/distr-sh/distr/internal/types"
	. "github.com/onsi/gomega"
)

func validCreateServiceAccountRequest() api.CreateServiceAccountRequest {
	return api.CreateServiceAccountRequest{
		Name:        "ci-bot",
		Description: new("runs the pipeline"),
		UserRole:    types.UserRoleReadWrite,
	}
}

func TestCreateServiceAccountRequestValidate(t *testing.T) {
	g := NewWithT(t)

	r := validCreateServiceAccountRequest()
	g.Expect(r.Validate()).To(Succeed())

	for name, mutate := range map[string]func(r *api.CreateServiceAccountRequest){
		"empty name":    func(r *api.CreateServiceAccountRequest) { r.Name = "" },
		"blank name":    func(r *api.CreateServiceAccountRequest) { r.Name = "   " },
		"name too long": func(r *api.CreateServiceAccountRequest) { r.Name = strings.Repeat("a", 101) },
		"invalid role":  func(r *api.CreateServiceAccountRequest) { r.UserRole = "owner" },
	} {
		r = validCreateServiceAccountRequest()
		mutate(&r)
		g.Expect(r.Validate()).To(HaveOccurred(), name)
	}
}

func TestCreateServiceAccountRequestNormalize(t *testing.T) {
	g := NewWithT(t)

	r := validCreateServiceAccountRequest()
	r.Name = "  ci-bot  "
	r.Description = new("  runs the pipeline  ")
	g.Expect(r.Validate()).To(Succeed())
	g.Expect(r.Name).To(Equal("ci-bot"))
	g.Expect(r.Description).To(Equal(new("runs the pipeline")))
}

func TestUpdateServiceAccountRequestValidate(t *testing.T) {
	g := NewWithT(t)

	r := api.UpdateServiceAccountRequest{Name: "ci-bot", UserRole: types.UserRoleReadOnly}
	g.Expect(r.Validate()).To(Succeed())

	r.UserRole = "owner"
	g.Expect(r.Validate()).To(HaveOccurred())
}
