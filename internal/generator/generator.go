package generator

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/fatih/color"
	"github.com/whyujjwal/stackgen/internal/config"
)

// Generator is the main project generator interface
type Generator interface {
	Generate(cfg *config.ProjectConfig) error
}

// ProjectGenerator orchestrates the generation of project files
type ProjectGenerator struct {
	generators []Generator
}

// NewProjectGenerator creates a new project generator
func NewProjectGenerator() *ProjectGenerator {
	return &ProjectGenerator{
		generators: []Generator{},
	}
}

// Generate creates the complete project structure
func (pg *ProjectGenerator) Generate(cfg *config.ProjectConfig) error {
	color.Green("\n🏗️  Generating project: %s\n\n", cfg.ProjectName)

	// Create project directory
	if err := os.MkdirAll(cfg.ProjectName, 0755); err != nil {
		return fmt.Errorf("failed to create project directory: %w", err)
	}

	cfg.OutputPath = cfg.ProjectName

	// Generate based on stack
	var stackGen Generator
	switch cfg.Stack {
	case config.StackReactNode:
		stackGen = NewReactNodeGenerator()
	case config.StackFastAPIReact:
		stackGen = NewFastAPIReactGenerator()
	default:
		return fmt.Errorf("unsupported stack: %s", cfg.Stack)
	}

	// Generate stack-specific structure
	if err := stackGen.Generate(cfg); err != nil {
		return fmt.Errorf("failed to generate stack: %w", err)
	}

	// Generate Docker configuration if requested
	if cfg.Docker {
		dockerGen := NewDockerGenerator()
		if err := dockerGen.Generate(cfg); err != nil {
			return fmt.Errorf("failed to generate Docker config: %w", err)
		}
	}

	// Generate environment configuration
	envGen := NewEnvGenerator()
	if err := envGen.Generate(cfg); err != nil {
		return fmt.Errorf("failed to generate environment config: %w", err)
	}

	// Generate LLM skills files
	if cfg.LLMSkills {
		llmGen := NewLLMSkillsGenerator()
		if err := llmGen.Generate(cfg); err != nil {
			return fmt.Errorf("failed to generate LLM skills: %w", err)
		}
	}

	// Generate README
	readmeGen := NewReadmeGenerator()
	if err := readmeGen.Generate(cfg); err != nil {
		return fmt.Errorf("failed to generate README: %w", err)
	}

	// Initialize git if requested
	if cfg.Git {
		gitGen := NewGitGenerator()
		if err := gitGen.Generate(cfg); err != nil {
			return fmt.Errorf("failed to initialize git: %w", err)
		}
	}

	// Generate CI/CD if requested
	if cfg.CI {
		ciGen := NewCIGenerator()
		if err := ciGen.Generate(cfg); err != nil {
			return fmt.Errorf("failed to generate CI/CD: %w", err)
		}
	}

	color.Green("\n✅ Project generated successfully!\n")
	fmt.Println()
	color.Cyan("Next steps:")
	fmt.Printf("  cd %s\n", cfg.ProjectName)

	if cfg.Docker {
		fmt.Println("  docker-compose up")
	} else {
		switch cfg.Stack {
		case config.StackReactNode:
			fmt.Println("  npm install")
			fmt.Println("  npm run dev")
		case config.StackFastAPIReact:
			fmt.Println("  python -m venv venv")
			fmt.Println("  source venv/bin/activate")
			fmt.Println("  pip install -r backend/requirements.txt")
			fmt.Println("  cd frontend && npm install")
		}
	}

	fmt.Println()
	return nil
}

// WriteFile writes content to a file, creating directories as needed
func WriteFile(path, content string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0644)
}

// WriteExecutableFile writes an executable file
func WriteExecutableFile(path, content string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0755)
}
