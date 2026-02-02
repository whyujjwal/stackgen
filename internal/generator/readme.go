package generator

import (
	"path/filepath"

	"github.com/fatih/color"
	"github.com/whyujjwal/stackgen/internal/config"
	"github.com/whyujjwal/stackgen/internal/templates"
)

// ReadmeGenerator generates project README
type ReadmeGenerator struct{}

// NewReadmeGenerator creates a new README generator
func NewReadmeGenerator() *ReadmeGenerator {
	return &ReadmeGenerator{}
}

// Generate creates project README
func (g *ReadmeGenerator) Generate(cfg *config.ProjectConfig) error {
	color.Yellow("📝 Generating README...")

	readme := templates.ProjectReadme(cfg)
	if err := WriteFile(filepath.Join(cfg.OutputPath, "README.md"), readme); err != nil {
		return err
	}

	color.Green("  ✓ README generated")
	return nil
}
