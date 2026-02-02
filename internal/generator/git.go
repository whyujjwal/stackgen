package generator

import (
	"os/exec"
	"path/filepath"

	"github.com/fatih/color"
	"github.com/whyujjwal/stackgen/internal/config"
	"github.com/whyujjwal/stackgen/internal/templates"
)

// GitGenerator initializes git repository
type GitGenerator struct{}

// NewGitGenerator creates a new Git generator
func NewGitGenerator() *GitGenerator {
	return &GitGenerator{}
}

// Generate initializes git repository
func (g *GitGenerator) Generate(cfg *config.ProjectConfig) error {
	color.Yellow("📚 Initializing git repository...")

	// Create .gitignore
	gitignore := templates.GitIgnore(cfg)
	if err := WriteFile(filepath.Join(cfg.OutputPath, ".gitignore"), gitignore); err != nil {
		return err
	}

	// Initialize git
	cmd := exec.Command("git", "init")
	cmd.Dir = cfg.OutputPath
	if err := cmd.Run(); err != nil {
		color.Yellow("  ⚠ Could not initialize git (is git installed?)")
		return nil
	}

	// Initial commit
	addCmd := exec.Command("git", "add", ".")
	addCmd.Dir = cfg.OutputPath
	if err := addCmd.Run(); err != nil {
		return nil
	}

	commitCmd := exec.Command("git", "commit", "-m", "Initial commit from Project Scaffold Agent")
	commitCmd.Dir = cfg.OutputPath
	if err := commitCmd.Run(); err != nil {
		return nil
	}

	color.Green("  ✓ Git repository initialized")
	return nil
}
