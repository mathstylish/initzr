package spring

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Option represents a selectable item.
type Option struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Desc string `json:"description"`
}

// OptionGroup is a named category that groups related options.
type OptionGroup struct {
	Name   string   `json:"name"`
	Values []Option `json:"values"`
}

// SimpleField is a field with a default value and a list of options.
type SimpleField struct {
	Default string   `json:"default"`
	Values  []Option `json:"values"`
}

// DepsField holds dependency groups.
type DepsField struct {
	Values []OptionGroup `json:"values"`
}

// StringField holds a field that only carries a default string value.
type StringField struct {
	Default string `json:"default"`
}

// Metadata mirrors the relevant parts of the start.spring.io JSON response.
type Metadata struct {
	Type         SimpleField `json:"type"`
	Language     SimpleField `json:"language"`
	BootVersion  SimpleField `json:"bootVersion"`
	Packaging    SimpleField `json:"packaging"`
	JavaVersion  SimpleField `json:"javaVersion"`
	Dependencies DepsField   `json:"dependencies"`
	GroupID      StringField `json:"groupId"`
	ArtifactID   StringField `json:"artifactId"`
	Name         StringField `json:"name"`
	Description  StringField `json:"description"`
	PackageName  StringField `json:"packageName"`
}

// FetchMetadata retrieves live metadata from the start.spring.io client endpoint.
func FetchMetadata() (*Metadata, error) {
	req, err := http.NewRequest(http.MethodGet, "https://start.spring.io/metadata/client", nil)
	if err != nil {
		return nil, fmt.Errorf("could not create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("could not reach start.spring.io — check your internet connection: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("start.spring.io returned HTTP %d", resp.StatusCode)
	}

	var meta Metadata
	if err := json.NewDecoder(resp.Body).Decode(&meta); err != nil {
		return nil, fmt.Errorf("could not parse start.spring.io response: %w", err)
	}
	return &meta, nil
}
