package provider

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccExtensionConfigResource(t *testing.T) {
	if apiSemver.Lt(NewSemver(5, 0, 0)) {
		t.SkipNow()
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig + `
resource "dependencytrack_extension_config" "test" {
	extension_point = "vuln-analyzer"
	extension = "internal"
	config = jsonencode({ enabled = true })
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("dependencytrack_extension_config.test", "extension_point", "vuln-analyzer"),
					resource.TestCheckResourceAttr("dependencytrack_extension_config.test", "extension", "internal"),
					resource.TestCheckResourceAttr("dependencytrack_extension_config.test", "config", `{"enabled":true}`),
				),
			},
			{
				ResourceName:                         "dependencytrack_extension_config.test",
				ImportState:                          true,
				ImportStateId:                        "vuln-analyzer/internal",
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "extension_point",
			},
			{
				Config: providerConfig + `
resource "dependencytrack_extension_config" "test" {
	extension_point = "vuln-analyzer"
	extension = "internal"
	config = jsonencode({ enabled = false })
}
`,
				Check: resource.TestCheckResourceAttr("dependencytrack_extension_config.test", "config", `{"enabled":false}`),
			},
			{
				Config: providerConfig + `
resource "dependencytrack_extension_config" "test" {
	extension_point = "vuln-analyzer"
	extension = "internal"
	config = jsonencode({ enabled = false })
}
`,
				Destroy: true,
			},
			{
				Config: providerConfig + `
data "dependencytrack_extension_config" "test" {
	extension_point = "vuln-analyzer"
	extension = "internal"
}
`,
				Check: resource.TestCheckResourceAttr("data.dependencytrack_extension_config.test", "config", `{"enabled":false}`),
			},
		},
	})
}

func TestAccExtensionConfigResourceOSV(t *testing.T) {
	if apiSemver.Lt(NewSemver(5, 0, 0)) {
		t.SkipNow()
	}
	config := func(ecosystems string) string {
		return providerConfig + `
data "dependencytrack_extension_config" "osv" {
	extension_point = "vuln-data-source"
	extension = "osv"
}
resource "dependencytrack_extension_config" "test" {
	extension_point = "vuln-data-source"
	extension = "osv"
	config = jsonencode(merge(jsondecode(data.dependencytrack_extension_config.osv.config), {
		ecosystems = [` + ecosystems + `]
	}))
}
`
	}
	checkEcosystems := func(expected []string) resource.TestCheckFunc {
		return resource.TestCheckResourceAttrWith("dependencytrack_extension_config.test", "config", func(value string) error {
			var config struct {
				Ecosystems []string `json:"ecosystems"`
			}
			err := json.Unmarshal([]byte(value), &config)
			if err != nil {
				return fmt.Errorf("decode extension configuration: %w", err)
			}
			if !slices.Equal(config.Ecosystems, expected) {
				return fmt.Errorf("unexpected ecosystems: %v", config.Ecosystems)
			}
			return nil
		})
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(`"Maven","Go","npm","PyPI","NuGet","crates.io","RubyGems","Packagist","Hex","Pub"`),
				Check:  checkEcosystems([]string{"Maven", "Go", "npm", "PyPI", "NuGet", "crates.io", "RubyGems", "Packagist", "Hex", "Pub"}),
			},
			{
				Config: config(`"Maven","Go","npm","PyPI","NuGet"`),
				Check:  checkEcosystems([]string{"Maven", "Go", "npm", "PyPI", "NuGet"}),
			},
		},
	})
}

func TestExtensionConfigJSON(t *testing.T) {
	for _, test := range []struct {
		value string
		valid bool
	}{
		{`{"enabled":true}`, true},
		{`{}`, true},
		{`null`, false},
		{`[]`, false},
		{`"text"`, false},
		{`{`, false},
		{`{} {}`, false},
	} {
		_, err := parseExtensionConfig(test.value)
		if (err == nil) != test.valid {
			t.Errorf("parseExtensionConfig(%q): %v", test.value, err)
		}
	}
}

func TestExtensionConfigPreservesJSONNumbers(t *testing.T) {
	const input = `{"number":9007199254740993}`
	config, err := parseExtensionConfig(input)
	if err != nil {
		t.Fatal(err)
	}
	output, err := json.Marshal(config.Config)
	if err != nil {
		t.Fatal(err)
	}
	if string(output) != input {
		t.Errorf("configuration changed: %s", output)
	}
}

func TestExtensionIdentity(t *testing.T) {
	for _, value := range []string{"", ".", "..", "a/b", "a?b", "a#b", "a%2fb"} {
		_, err := extensionIdentity(value, "extension")
		if err == nil {
			t.Errorf("accepted invalid extension point %q", value)
		}
	}
}
