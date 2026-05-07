package spring

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/mathstylish/initzr/internal/model"
)

// Download fetches the generated project zip from start.spring.io.
func Download(cfg *model.ProjectConfig) ([]byte, error) {
	params := url.Values{
		"type":                    {cfg.Type},
		"language":                {cfg.Language},
		"bootVersion":             {cfg.BootVersion},
		"baseDir":                 {cfg.ArtifactID},
		"groupId":                 {cfg.GroupID},
		"artifactId":              {cfg.ArtifactID},
		"name":                    {cfg.Name},
		"description":             {cfg.Description},
		"packageName":             {cfg.PackageName},
		"packaging":               {cfg.Packaging},
		"javaVersion":             {cfg.JavaVersion},
		"configurationFileFormat": {cfg.ConfigurationFileFormat},
	}

	if len(cfg.Dependencies) > 0 {
		params.Set("dependencies", strings.Join(cfg.Dependencies, ","))
	}

	apiURL := "https://start.spring.io/starter.zip?" + params.Encode()

	resp, err := http.Get(apiURL) //nolint:noctx
	if err != nil {
		return nil, fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("start.spring.io error %d: %s", resp.StatusCode, string(body))
	}

	return io.ReadAll(resp.Body)
}
