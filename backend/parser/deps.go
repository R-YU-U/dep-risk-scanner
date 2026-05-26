package parser

import (
	"encoding/json"
	"strings"
)

// Dependency is one package with its version.
type Dependency struct {
	Name    	string `json:"name"`
	Version 	string `json:"version"`
	Ecosystem 	string `json:"ecosystem"`
}

// packageJSON mirrors the shape of a package.json file.
type packageJSON struct {
	Dependencies 	map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

// ParsePackageJSON takes the raw file content as a string
// and returns a slice (array) of Dependency structs.
func ParsePackageJSON(content string) ([]Dependency, error) {
	var pkg packageJSON

	err := json.Unmarshal([]byte(content), &pkg)
	if err != nil {
		return nil, err
	}

	var deps []Dependency

	// Process regular dependencies
	for name, version := range pkg.Dependencies {
		deps = append(deps, Dependency{
			Name:      name,
			Version:   cleanVersion(version),
			Ecosystem: "npm",
		})
	}

	// Process development dependencies
	for name, version := range pkg.DevDependencies {
		deps = append(deps, Dependency{
			Name:      name,
			Version:   cleanVersion(version),
			Ecosystem: "npm",
		})
	}

	return deps, nil
}

// ParseGoMod reads a go.mod file content and extracts dependencies.
func ParseGoMod(content string) ([]Dependency, error) {
	var deps []Dependency

	lines := strings.Split(content, "\n")
	
	inRequireBlock := false

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "require (" {
			inRequireBlock = true
			continue
		}
		if line == ")" {
			inRequireBlock = false
			continue
		}

		if strings.HasPrefix(line, "require ") {
			line = strings.TrimPrefix(line, "require ")
			line = strings.TrimSpace(line)
			if dep := ParseGoModLine(line); dep != nil {
				deps = append(deps, *dep)
			}
			continue
		}

		if inRequireBlock && line != "" && !strings.HasPrefix(line, "//") {
			if dep := ParseGoModLine(line); dep != nil {
				deps = append(deps, *dep)
			}
		}
	}

	return deps, nil
}

// parseGoModLine parses one line like: github.com/gin-gonic/gin v1.9.1
func ParseGoModLine(line string) *Dependency {
	// Skip indirect deps and blank lines
    if strings.Contains(line, "// indirect") || line == "" {
        return nil
    }

	parts := strings.Fields(line) // split by whitespace
	if len(parts) < 2 {
		return nil
	}

	return &Dependency{
		Name:      parts[0],
		Version:   strings.TrimPrefix(parts[1], "V"), // strip leading "v" from "v1.9.1"
		Ecosystem: "Go",
	}
}

// cleanVersion removes npm version prefixes like ^ and ~
func cleanVersion(version string) string {
	return strings.TrimLeft(version, "^~><= ")
}