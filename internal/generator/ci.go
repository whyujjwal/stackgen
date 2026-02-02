package generator

import (
	"path/filepath"

	"github.com/fatih/color"
	"github.com/whyujjwal/stackgen/internal/config"
	"github.com/whyujjwal/stackgen/internal/templates"
)

// CIGenerator generates CI/CD configuration
type CIGenerator struct{}

// NewCIGenerator creates a new CI generator
func NewCIGenerator() *CIGenerator {
	return &CIGenerator{}
}

// Generate creates CI/CD configuration
func (g *CIGenerator) Generate(cfg *config.ProjectConfig) error {
	color.Yellow("⚙️  Generating CI/CD configuration...")

	workflow := templates.GitHubActionsWorkflow(cfg)
	if err := WriteFile(filepath.Join(cfg.OutputPath, ".github", "workflows", "ci.yml"), workflow); err != nil {
		return err
	}

	color.Green("  ✓ CI/CD configuration generated")
	return nil
}
