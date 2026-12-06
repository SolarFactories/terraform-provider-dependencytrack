package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccExtensionConfigDataSource(t *testing.T) {
	if apiSemver.Lt(NewSemver(5, 0, 0)) {
		t.SkipNow()
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: providerConfig + `
data "dependencytrack_extension_config" "test" {
	extension_point = "vuln-analyzer"
	extension = "internal"
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.dependencytrack_extension_config.test", "extension_point", "vuln-analyzer"),
				resource.TestCheckResourceAttr("data.dependencytrack_extension_config.test", "extension", "internal"),
				resource.TestMatchResourceAttr("data.dependencytrack_extension_config.test", "config", regexp.MustCompile(`"enabled":(true|false)`)),
			),
		}},
	})
}
