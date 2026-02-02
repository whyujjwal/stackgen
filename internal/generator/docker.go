package generator

import (
	"path/filepath"

	"github.com/fatih/color"
	"github.com/whyujjwal/stackgen/internal/config"
	"github.com/whyujjwal/stackgen/internal/templates"
)

// DockerGenerator generates Docker configuration files
type DockerGenerator struct{}

// NewDockerGenerator creates a new Docker generator
func NewDockerGenerator() *DockerGenerator {
	return &DockerGenerator{}
}

// Generate creates Docker configuration files
func (g *DockerGenerator) Generate(cfg *config.ProjectConfig) error {
	color.Yellow("🐳 Generating Docker configuration...")

	// docker-compose.yml
	dockerCompose := templates.DockerCompose(cfg)
	if err := WriteFile(filepath.Join(cfg.OutputPath, "docker-compose.yml"), dockerCompose); err != nil {
		return err
	}

	// Backend Dockerfile
	backendDockerfile := templates.BackendDockerfile(cfg)
	if err := WriteFile(filepath.Join(cfg.OutputPath, "backend", "Dockerfile"), backendDockerfile); err != nil {
		return err
	}

	// Frontend Dockerfile
	frontendDockerfile := templates.FrontendDockerfile(cfg)
	if err := WriteFile(filepath.Join(cfg.OutputPath, "frontend", "Dockerfile"), frontendDockerfile); err != nil {
		return err
	}

	// .dockerignore files
	dockerIgnore := templates.DockerIgnore(cfg)
	if err := WriteFile(filepath.Join(cfg.OutputPath, "backend", ".dockerignore"), dockerIgnore); err != nil {
		return err
	}
	if err := WriteFile(filepath.Join(cfg.OutputPath, "frontend", ".dockerignore"), dockerIgnore); err != nil {
		return err
	}

	color.Green("  ✓ Docker configuration generated")
	return nil
}
