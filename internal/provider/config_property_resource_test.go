package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccConfigPropertyResourceV4(t *testing.T) {
	if apiSemver.Major > 4 {
		t.SkipNow()
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing.
			{
				Config: providerConfig + `
resource "dependencytrack_config_property" "testbool" {
	group = "email"
	name = "smtp.enabled"
	value = "true"
	type = "BOOLEAN"
}
resource "dependencytrack_config_property" "teststring" {
	group = "email"
	name = "subject.prefix"
	value = "TF Test"
	type = "STRING"
}
resource "dependencytrack_config_property" "testencrypted" {
	group = "email"
	name = "smtp.password"
	value = "TEST_PASSWORD"
	type = "ENCRYPTEDSTRING"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "id", "email/smtp.enabled"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "group", "email"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "name", "smtp.enabled"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "value", "true"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "type", "BOOLEAN"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "description", "Flag to enable/disable SMTP"),
					//
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "id", "email/subject.prefix"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "group", "email"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "name", "subject.prefix"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "value", "TF Test"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "type", "STRING"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "description", "The Prefix Subject email to use"),
					//
					resource.TestCheckResourceAttr("dependencytrack_config_property.testencrypted", "group", "email"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testencrypted", "name", "smtp.password"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testencrypted", "value", "TEST_PASSWORD"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testencrypted", "type", "ENCRYPTEDSTRING"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testencrypted", "description",
						"The optional password for the username used for authentication",
					),
				),
			},
			// ImportState testing.
			{
				ResourceName:      "dependencytrack_config_property.testbool",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      "dependencytrack_config_property.teststring",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:            "dependencytrack_config_property.testencrypted",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"value"},
			},
			// Update and Read testing.
			{
				Config: providerConfig + `
resource "dependencytrack_config_property" "testbool" {
	group = "email"
	name = "smtp.enabled"
	value = "false"
	type = "BOOLEAN"

}
resource "dependencytrack_config_property" "teststring" {
	group = "email"
	name = "subject.prefix"
	value = "TF Test with Update"
	type = "STRING"
}
resource "dependencytrack_config_property" "testencrypted" {
	group = "email"
	name = "smtp.password"
	value = "TEST_PASSWORD_WITH_CHANGE"
	type = "ENCRYPTEDSTRING"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "id", "email/smtp.enabled"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "group", "email"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "name", "smtp.enabled"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "value", "false"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "type", "BOOLEAN"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "description", "Flag to enable/disable SMTP"),
					//
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "id", "email/subject.prefix"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "group", "email"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "name", "subject.prefix"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "value", "TF Test with Update"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "type", "STRING"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "description", "The Prefix Subject email to use"),
					//
					resource.TestCheckResourceAttr("dependencytrack_config_property.testencrypted", "group", "email"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testencrypted", "name", "smtp.password"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testencrypted", "value", "TEST_PASSWORD_WITH_CHANGE"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testencrypted", "type", "ENCRYPTEDSTRING"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testencrypted", "description",
						"The optional password for the username used for authentication",
					),
				),
			},
		},
	})
}

func TestAccConfigPropertyResourceV5(t *testing.T) {
	if apiSemver.Major < 5 {
		t.SkipNow()
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing.
			{
				Config: providerConfig + `
resource "dependencytrack_config_property" "testbool" {
	group = "access-management"
	name = "acl.enabled"
	value = "false"
	type = "BOOLEAN"
}
resource "dependencytrack_config_property" "teststring" {
	group = "artifact"
	name = "bom.validation.mode"
	value = "ENABLED"
	type = "STRING"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "id", "access-management/acl.enabled"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "group", "access-management"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "name", "acl.enabled"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "value", "false"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "type", "BOOLEAN"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "description",
						"Flag to enable/disable access control to projects in the portfolio",
					),
					//
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "id", "artifact/bom.validation.mode"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "group", "artifact"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "name", "bom.validation.mode"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "value", "ENABLED"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "type", "STRING"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "description", "Flag to control the BOM validation mode"),
				),
			},
			// ImportState testing.
			{
				ResourceName:      "dependencytrack_config_property.testbool",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      "dependencytrack_config_property.teststring",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing.
			{
				Config: providerConfig + `
resource "dependencytrack_config_property" "testbool" {
	group = "access-management"
	name = "acl.enabled"
	value = "true"
	type = "BOOLEAN"
}
resource "dependencytrack_config_property" "teststring" {
	group = "artifact"
	name = "bom.validation.mode"
	value = "DISABLED"
	type = "STRING"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "id", "access-management/acl.enabled"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "group", "access-management"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "name", "acl.enabled"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "value", "true"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "type", "BOOLEAN"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.testbool", "description",
						"Flag to enable/disable access control to projects in the portfolio",
					),
					//
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "id", "artifact/bom.validation.mode"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "group", "artifact"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "name", "bom.validation.mode"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "value", "DISABLED"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "type", "STRING"),
					resource.TestCheckResourceAttr("dependencytrack_config_property.teststring", "description", "Flag to control the BOM validation mode"),
				),
			},
		},
	})
}

func TestAccConfigPropertyResourceRegression149(t *testing.T) {
	// Regression test for https://github.com/SolarFactories/terraform-provider-dependencytrack/issues/149
	if apiSemver.Major > 4 {
		// NOTE: Will need similar test when relevant extension-point is added to re-enable this management in v5.
		t.Skip("TODO: OSV configuration was removed from config properties, and moved to an extension point.")
	}
	//	Default return value for `google.osv.enabled` is a sorted list, e.g. `Debian;Alpine;NuGet` / `Debian;Go;Alpine;NuGet`.
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing.
			{
				Config: providerConfig + `
resource "dependencytrack_config_property" "dt_config" {
	group = "vuln-source"
	name = "google.osv.enabled"
	value = "Alpine;Debian;NuGet"
	type = "STRING"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("dependencytrack_config_property.dt_config", "value", "Alpine;Debian;NuGet"),
				),
			},
			// Update and Read testing.
			{
				Config: providerConfig + `
resource "dependencytrack_config_property" "dt_config" {
	group = "vuln-source"
	name = "google.osv.enabled"
	value = "Alpine;Debian;NuGet;Go"
	type = "STRING"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("dependencytrack_config_property.dt_config", "value", "Alpine;Debian;NuGet;Go"),
				),
			},
		},
	})
}
