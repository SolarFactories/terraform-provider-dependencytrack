package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccProjectPropertiesDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig + `
resource "dependencytrack_project" "test" {
	name = "ProjectPropertiesDataSourceTest"
}
resource "dependencytrack_project_property" "test1" {
	project = dependencytrack_project.test.id
	group = "Group1"
	name = "Name1"
	value = "Value1"
	type = "STRING"
	description = "Description1"
}
resource "dependencytrack_project_property" "test2" {
	project = dependencytrack_project.test.id
	group = "Group2"
	name = "Name2"
	value = "2"
	type = "INTEGER"
	description = "Description2"
}

data "dependencytrack_project_properties" "test" {
	project = dependencytrack_project.test.id
	depends_on = [
		dependencytrack_project_property.test1,
		dependencytrack_project_property.test2
	]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"data.dependencytrack_project_properties.test", "project",
						"dependencytrack_project.test", "id",
					),
					resource.TestCheckResourceAttr("data.dependencytrack_project_properties.test", "properties.#", "2"),
					//
					resource.TestCheckResourceAttr("data.dependencytrack_project_properties.test", "properties.0.group", "Group1"),
					resource.TestCheckResourceAttr("data.dependencytrack_project_properties.test", "properties.0.name", "Name1"),
					resource.TestCheckResourceAttr("data.dependencytrack_project_properties.test", "properties.0.value", "Value1"),
					resource.TestCheckResourceAttr("data.dependencytrack_project_properties.test", "properties.0.type", "STRING"),
					resource.TestCheckResourceAttr("data.dependencytrack_project_properties.test", "properties.0.description", "Description1"),
					//
					resource.TestCheckResourceAttr("data.dependencytrack_project_properties.test", "properties.1.group", "Group2"),
					resource.TestCheckResourceAttr("data.dependencytrack_project_properties.test", "properties.1.name", "Name2"),
					resource.TestCheckResourceAttr("data.dependencytrack_project_properties.test", "properties.1.value", "2"),
					resource.TestCheckResourceAttr("data.dependencytrack_project_properties.test", "properties.1.type", "INTEGER"),
					resource.TestCheckResourceAttr("data.dependencytrack_project_properties.test", "properties.1.description", "Description2"),
				),
			},
			{
				// NOTE: Would otherwise attempt to delete project properties in parallel with project.
				Config: providerConfig + `
resource "dependencytrack_project" "test" {
	name = "ProjectPropertiesDataSourceTest"
}
`,
			},
		},
	})
}
