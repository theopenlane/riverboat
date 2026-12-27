//go:build trustcenter

package trustcenter

import (
	"github.com/theopenlane/corejobs"

	"github.com/theopenlane/riverboat/pkg/jobs"
)

// Workers holds the configuration for additional trust center specific workers
type Workers struct {
	// OpenlaneConfig configuration for openlane jobs, this is shared across multiple workers
	// if a worker needs specific configuration, it can be set in the worker's config
	OpenlaneConfig jobs.OpenlaneConfig `koanf:"openlaneconfig" json:"openlaneconfig"`

	// EmailConfig configuration for trust center email templates, this is shared across multiple workers
	// if a worker needs specific configuration, it can be set in the worker's config
	EmailConfig jobs.EmailTemplateConfig `koanf:"emailconfig" json:"emailconfig"`

	// CreateCustomDomainWorker configuration for creating custom domains
	CreateCustomDomainWorker corejobs.CreateCustomDomainWorker `koanf:"createcustomdomainworker" json:"createcustomdomainworker"`

	// ValidateCustomDomainWorker configuration for validating custom domains
	ValidateCustomDomainWorker corejobs.ValidateCustomDomainWorker `koanf:"validatecustomdomainworker" json:"validatecustomdomainworker"`

	// DeleteCustomDomainWorker configuration for deleting custom domains
	DeleteCustomDomainWorker corejobs.DeleteCustomDomainWorker `koanf:"deletecustomdomainworker" json:"deletecustomdomainworker"`

	// WatermarkDocWorker configuration for watermarking documents
	WatermarkDocWorker corejobs.WatermarkDocWorker `koanf:"watermarkdocworker" json:"watermarkdocworker"`

	// CreatePirschDomainWorker configuration for creating Pirsch domains
	CreatePirschDomainWorker corejobs.CreatePirschDomainWorker `koanf:"createpirschdomainworker" json:"createpirschdomainworker"`

	// DeletePirschDomainWorker configuration for deleting Pirsch domains
	DeletePirschDomainWorker corejobs.DeletePirschDomainWorker `koanf:"deletepirschdomainworker" json:"deletepirschdomainworker"`

	// UpdatePirschDomainWorker configuration for updating Pirsch domains
	UpdatePirschDomainWorker corejobs.UpdatePirschDomainWorker `koanf:"updatepirschdomainworker" json:"updatepirschdomainworker"`

	// add more trust center specific workers here
}
