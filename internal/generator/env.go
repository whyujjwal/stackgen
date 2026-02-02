package generator

import (
	"path/filepath"

	"github.com/fatih/color"
	"github.com/whyujjwal/stackgen/internal/config"
	"github.com/whyujjwal/stackgen/internal/templates"
)

// EnvGenerator generates environment configuration files
type EnvGenerator struct{}

// NewEnvGenerator creates a new environment generator
func NewEnvGenerator() *EnvGenerator {
	return &EnvGenerator{}
}

// Generate creates environment files
func (g *EnvGenerator) Generate(cfg *config.ProjectConfig) error {
	color.Yellow("🔐 Generating environment configuration...")

	// Backend .env.example
	backendEnv := templates.BackendEnvExample(cfg)
	if err := WriteFile(filepath.Join(cfg.OutputPath, "backend", ".env.example"), backendEnv); err != nil {
		return err
	}

	// Create actual .env from template
	if err := WriteFile(filepath.Join(cfg.OutputPath, "backend", ".env"), backendEnv); err != nil {
		return err
	}

	// Frontend .env.example
	frontendEnv := templates.FrontendEnvExample(cfg)
	if err := WriteFile(filepath.Join(cfg.OutputPath, "frontend", ".env.example"), frontendEnv); err != nil {
		return err
	}

	color.Green("  ✓ Environment configuration generated")
	return nil
}
