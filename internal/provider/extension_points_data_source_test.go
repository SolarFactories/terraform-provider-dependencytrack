package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccExtensionPointsDataSource(t *testing.T) {
	if apiSemver.Lt(NewSemver(5, 0, 0)) {
		t.SkipNow()
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: providerConfig + `
data "dependencytrack_extension_points" "test" {}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrSet("data.dependencytrack_extension_points.test", "extension_points.0.name"),
			),
		}},
	})
}
