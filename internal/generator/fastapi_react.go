package generator

import (
	"path/filepath"

	"github.com/fatih/color"
	"github.com/whyujjwal/stackgen/internal/config"
	"github.com/whyujjwal/stackgen/internal/templates"
)

// FastAPIReactGenerator generates FastAPI + React projects
type FastAPIReactGenerator struct{}

// NewFastAPIReactGenerator creates a new FastAPI + React generator
func NewFastAPIReactGenerator() *FastAPIReactGenerator {
	return &FastAPIReactGenerator{}
}

// Generate creates the FastAPI + React project structure
func (g *FastAPIReactGenerator) Generate(cfg *config.ProjectConfig) error {
	color.Yellow("📦 Generating FastAPI + React structure...")

	// Generate backend
	if err := g.generateBackend(cfg); err != nil {
		return err
	}

	// Generate frontend (reuse React frontend generator)
	reactGen := NewReactNodeGenerator()
	if err := reactGen.generateFrontend(cfg); err != nil {
		return err
	}

	return nil
}

func (g *FastAPIReactGenerator) generateBackend(cfg *config.ProjectConfig) error {
	backendPath := filepath.Join(cfg.OutputPath, "backend")

	// requirements.txt
	requirements := templates.FastAPIRequirements(cfg)
	if err := WriteFile(filepath.Join(backendPath, "requirements.txt"), requirements); err != nil {
		return err
	}

	// main.py
	mainPy := templates.FastAPIMain(cfg)
	if err := WriteFile(filepath.Join(backendPath, "app", "main.py"), mainPy); err != nil {
		return err
	}

	// config.py
	configPy := templates.FastAPIConfig(cfg)
	if err := WriteFile(filepath.Join(backendPath, "app", "config.py"), configPy); err != nil {
		return err
	}

	// __init__.py files
	if err := WriteFile(filepath.Join(backendPath, "app", "__init__.py"), ""); err != nil {
		return err
	}
	if err := WriteFile(filepath.Join(backendPath, "app", "api", "__init__.py"), ""); err != nil {
		return err
	}
	if err := WriteFile(filepath.Join(backendPath, "app", "api", "routes", "__init__.py"), ""); err != nil {
		return err
	}

	// Routes
	healthRoute := templates.FastAPIHealthRoute(cfg)
	if err := WriteFile(filepath.Join(backendPath, "app", "api", "routes", "health.py"), healthRoute); err != nil {
		return err
	}

	// Database
	if cfg.Database != config.DBNone {
		dbPy := templates.FastAPIDatabase(cfg)
		if err := WriteFile(filepath.Join(backendPath, "app", "db", "database.py"), dbPy); err != nil {
			return err
		}

		if err := WriteFile(filepath.Join(backendPath, "app", "db", "__init__.py"), ""); err != nil {
			return err
		}

		// Models
		if err := WriteFile(filepath.Join(backendPath, "app", "models", "__init__.py"), ""); err != nil {
			return err
		}

		modelPy := templates.FastAPIModel(cfg)
		if err := WriteFile(filepath.Join(backendPath, "app", "models", "user.py"), modelPy); err != nil {
			return err
		}
	}

	// Auth
	if cfg.Auth != config.AuthNone {
		authRoute := templates.FastAPIAuthRoute(cfg)
		if err := WriteFile(filepath.Join(backendPath, "app", "api", "routes", "auth.py"), authRoute); err != nil {
			return err
		}

		authUtils := templates.FastAPIAuthUtils(cfg)
		if err := WriteFile(filepath.Join(backendPath, "app", "core", "auth.py"), authUtils); err != nil {
			return err
		}

		if err := WriteFile(filepath.Join(backendPath, "app", "core", "__init__.py"), ""); err != nil {
			return err
		}
	}

	// Testing
	if cfg.Testing {
		testMain := templates.FastAPITestMain(cfg)
		if err := WriteFile(filepath.Join(backendPath, "tests", "test_main.py"), testMain); err != nil {
			return err
		}

		if err := WriteFile(filepath.Join(backendPath, "tests", "__init__.py"), ""); err != nil {
			return err
		}
	}

	color.Green("  ✓ Backend structure generated")
	return nil
}
