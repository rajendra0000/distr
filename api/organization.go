package api

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/distr-sh/distr/internal/types"
	"github.com/distr-sh/distr/internal/validation"
	"k8s.io/apimachinery/pkg/api/resource"
)

type UpdateOrganizationRequest struct {
	Name                                       string  `json:"name"`
	Slug                                       *string `json:"slug"`
	DockerPreConnectScript                     *string `json:"dockerPreConnectScript"`
	DockerPostConnectScript                    *string `json:"dockerPostConnectScript"`
	DockerConnectScriptIsSudo                  bool    `json:"dockerConnectScriptIsSudo"`
	KubernetesPreConnectScript                 *string `json:"kubernetesPreConnectScript"`
	KubernetesPostConnectScript                *string `json:"kubernetesPostConnectScript"`
	ArtifactVersionMutable                     bool    `json:"artifactVersionMutable"`
	PrePostScriptsEnabled                      bool    `json:"prePostScriptsEnabled"`
	ControllerImageRepository                  *string `json:"controllerImageRepository"`
	ControllerArtifactEntitlementBypassEnabled bool    `json:"controllerArtifactEntitlementBypassEnabled"`
	// DefaultControllerResources is the organization-wide default controller resource configuration.
	// A null value clears the default; when set, all four fields are required.
	DefaultControllerResources *DeploymentTargetResources `json:"defaultControllerResources"`
}

func (r *UpdateOrganizationRequest) Normalize() {
	if r.ControllerImageRepository == nil {
		return
	}
	if value := validation.NormalizeImageRepository(*r.ControllerImageRepository); value != "" {
		r.ControllerImageRepository = &value
	} else {
		r.ControllerImageRepository = nil
	}
}

func (r *UpdateOrganizationRequest) ValidateControllerImageRepository() error {
	if r.ControllerImageRepository == nil {
		return nil
	}
	return validation.ValidateImageRepository(*r.ControllerImageRepository)
}

func (r *UpdateOrganizationRequest) ValidateDefaultControllerResources() error {
	resources := r.DefaultControllerResources
	if resources == nil {
		return nil
	}
	fields := []struct {
		name  string
		value string
	}{
		{"CPU request", resources.CPURequest},
		{"memory request", resources.MemoryRequest},
		{"CPU limit", resources.CPULimit},
		{"memory limit", resources.MemoryLimit},
	}
	quantities := make(map[string]*resource.Quantity, len(fields))
	for _, f := range fields {
		if quantity, err := resource.ParseQuantity(f.value); err != nil {
			return fmt.Errorf("failed to parse %s: %w", f.name, err)
		} else {
			quantities[f.name] = &quantity
		}
	}
	if quantities["CPU request"].Cmp(*quantities["CPU limit"]) > 0 {
		return errors.New("CPU request must not exceed CPU limit")
	}
	if quantities["memory request"].Cmp(*quantities["memory limit"]) > 0 {
		return errors.New("memory request must not exceed memory limit")
	}
	return nil
}

type OrganizationResponse struct {
	types.Organization
	SubscriptionLimits                         SubscriptionLimits `json:"subscriptionLimits"`
	CurrentBillableUserAccountCount            int64              `json:"currentBillableUserAccountCount"`
	CurrentCustomerOrganizationCount           int64              `json:"currentCustomerOrganizationCount"`
	ControllerImageRepository                  *string            `json:"controllerImageRepository,omitempty"`
	DefaultControllerImageRepository           string             `json:"defaultControllerImageRepository"`
	ControllerArtifactEntitlementBypassEnabled bool               `json:"controllerArtifactEntitlementBypassEnabled"`
}

type OrganizationWebhookResponse struct {
	Configured bool `json:"configured"`
}

type UpdateOrganizationWebhookRequest struct {
	WebhookSecret *string `json:"webhookSecret"`
}

func (r UpdateOrganizationWebhookRequest) Validate() error {
	if r.WebhookSecret != nil {
		if ok, err := regexp.MatchString("^whsec_[A-Za-z0-9]{1,128}$", *r.WebhookSecret); err != nil {
			return err
		} else if !ok {
			return validation.NewValidationFailedError("invalid webhookSecret format")
		}
	}

	return nil
}
