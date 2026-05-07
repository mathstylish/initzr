package model

// ProjectConfig holds all user-selected options for the Spring project.
type ProjectConfig struct {
	Type                    string // maven-project | gradle-project | gradle-project-kotlin
	Language                string // java | kotlin | groovy
	BootVersion             string // e.g. 4.0.6, 3.5.14
	GroupID                 string
	ArtifactID              string
	Name                    string
	Description             string
	PackageName             string
	Packaging               string // jar | war
	ConfigurationFileFormat string // properties | yaml
	JavaVersion             string // 17 | 21 | 25 | 26
	Dependencies            []string
}
