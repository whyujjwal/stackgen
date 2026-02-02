package generator

import (
	"path/filepath"

	"github.com/fatih/color"
	"github.com/whyujjwal/stackgen/internal/config"
	"github.com/whyujjwal/stackgen/internal/templates"
)

// LLMSkillsGenerator generates LLM navigation files
type LLMSkillsGenerator struct{}

// NewLLMSkillsGenerator creates a new LLM skills generator
func NewLLMSkillsGenerator() *LLMSkillsGenerator {
	return &LLMSkillsGenerator{}
}

// Generate creates LLM navigation files
func (g *LLMSkillsGenerator) Generate(cfg *config.ProjectConfig) error {
	color.Yellow("🤖 Generating LLM skills files...")

	aiDir := filepath.Join(cfg.OutputPath, ".ai")

	// PROJECT_OVERVIEW.md
	overview := templates.LLMProjectOverview(cfg)
	if err := WriteFile(filepath.Join(aiDir, "PROJECT_OVERVIEW.md"), overview); err != nil {
		return err
	}

	// ARCHITECTURE.md
	architecture := templates.LLMArchitecture(cfg)
	if err := WriteFile(filepath.Join(aiDir, "ARCHITECTURE.md"), architecture); err != nil {
		return err
	}

	// NAVIGATION.md
	navigation := templates.LLMNavigation(cfg)
	if err := WriteFile(filepath.Join(aiDir, "NAVIGATION.md"), navigation); err != nil {
		return err
	}

	// COMMON_TASKS.md
	commonTasks := templates.LLMCommonTasks(cfg)
	if err := WriteFile(filepath.Join(aiDir, "COMMON_TASKS.md"), commonTasks); err != nil {
		return err
	}

	// SECURITY.md
	security := templates.LLMSecurity(cfg)
	if err := WriteFile(filepath.Join(aiDir, "SECURITY.md"), security); err != nil {
		return err
	}

	color.Green("  ✓ LLM skills files generated")
	return nil
}
