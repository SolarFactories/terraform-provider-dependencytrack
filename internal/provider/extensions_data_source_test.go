package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccExtensionsDataSource(t *testing.T) {
	if apiSemver.Lt(NewSemver(5, 0, 0)) {
		t.SkipNow()
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: providerConfig + `
data "dependencytrack_extensions" "test" {
	extension_point = "vuln-analyzer"
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.dependencytrack_extensions.test", "extension_point", "vuln-analyzer"),
				resource.TestCheckResourceAttrSet("data.dependencytrack_extensions.test", "extensions.0.name"),
				resource.TestCheckResourceAttrSet("data.dependencytrack_extensions.test", "extensions.0.configurable"),
				resource.TestCheckResourceAttrSet("data.dependencytrack_extensions.test", "extensions.0.testable"),
			),
		}},
	})
}
