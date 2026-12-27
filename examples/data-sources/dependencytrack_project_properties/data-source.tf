data "dependencytrack_project" "example" {
  name    = "Example"
  version = "v1"
}

data "dependencytrack_project_properties" "example" {
  project = data.dependencytrack_project.example.id
}
