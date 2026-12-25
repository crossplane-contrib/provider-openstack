package identity

import (
	"github.com/crossplane/upjet/v2/pkg/config"

	"github.com/crossplane-contrib/provider-openstack/internal/initializer/domain"
)

const (
	domainIDExtractor       = "github.com/crossplane-contrib/provider-openstack/apis/namespaced/identity/v1alpha1.ExtractDomainID()"
	identityProjectResource = "openstack_identity_project_v3"
)

// Configure configures individual resources by adding custom ResourceConfigurators.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator(identityProjectResource, func(r *config.Resource) {
		r.References["domain_id"] = config.Reference{
			TerraformName: identityProjectResource,
			Extractor:     domainIDExtractor,
		}
		r.InitializerFns = append(r.InitializerFns, domain.NewValidator)
	})
	p.AddResourceConfigurator("openstack_identity_user_v3", func(r *config.Resource) {
		r.References["domain_id"] = config.Reference{
			TerraformName: identityProjectResource,
			Extractor:     domainIDExtractor,
		}
		r.InitializerFns = append(r.InitializerFns, domain.NewValidator)
	})
	p.AddResourceConfigurator("openstack_identity_group_v3", func(r *config.Resource) {
		r.References["domain_id"] = config.Reference{
			TerraformName: identityProjectResource,
			Extractor:     domainIDExtractor,
		}
		r.InitializerFns = append(r.InitializerFns, domain.NewValidator)
	})
	p.AddResourceConfigurator("openstack_identity_role_v3", func(r *config.Resource) {
		r.References["domain_id"] = config.Reference{
			TerraformName: identityProjectResource,
			Extractor:     domainIDExtractor,
		}
		r.InitializerFns = append(r.InitializerFns, domain.NewValidator)
	})
	p.AddResourceConfigurator("openstack_identity_role_assignment_v3", func(r *config.Resource) {
		r.References["project_id"] = config.Reference{
			TerraformName: identityProjectResource,
		}
		r.References["domain_id"] = config.Reference{
			TerraformName: identityProjectResource,
			Extractor:     domainIDExtractor,
		}
		r.InitializerFns = append(r.InitializerFns, domain.NewValidator)
	})
	p.AddResourceConfigurator("openstack_identity_inherit_role_assignment_v3", func(r *config.Resource) {
		r.References["domain_id"] = config.Reference{
			TerraformName: identityProjectResource,
			Extractor:     domainIDExtractor,
		}
		r.InitializerFns = append(r.InitializerFns, domain.NewValidator)
	})
}
