package generator

import (
	"path/filepath"

	"github.com/fatih/color"
	"github.com/whyujjwal/stackgen/internal/config"
	"github.com/whyujjwal/stackgen/internal/templates"
)

// ReactNodeGenerator generates React + Node/Express projects
type ReactNodeGenerator struct{}

// NewReactNodeGenerator creates a new React + Node generator
func NewReactNodeGenerator() *ReactNodeGenerator {
	return &ReactNodeGenerator{}
}

// Generate creates the React + Node project structure
func (g *ReactNodeGenerator) Generate(cfg *config.ProjectConfig) error {
	color.Yellow("📦 Generating React + Node/Express structure...")

	// Generate backend
	if err := g.generateBackend(cfg); err != nil {
		return err
	}

	// Generate frontend
	if err := g.generateFrontend(cfg); err != nil {
		return err
	}

	// Generate root package.json for monorepo setup
	if err := g.generateRootPackageJSON(cfg); err != nil {
		return err
	}

	return nil
}

func (g *ReactNodeGenerator) generateBackend(cfg *config.ProjectConfig) error {
	backendPath := filepath.Join(cfg.OutputPath, "backend")

	// Package.json
	packageJSON := templates.ReactNodeBackendPackageJSON(cfg)
	if err := WriteFile(filepath.Join(backendPath, "package.json"), packageJSON); err != nil {
		return err
	}

	// Server entry point
	serverJS := templates.ReactNodeServer(cfg)
	if err := WriteFile(filepath.Join(backendPath, "src", "server.js"), serverJS); err != nil {
		return err
	}

	// App configuration
	appJS := templates.ReactNodeApp(cfg)
	if err := WriteFile(filepath.Join(backendPath, "src", "app.js"), appJS); err != nil {
		return err
	}

	// Config
	configJS := templates.ReactNodeConfig(cfg)
	if err := WriteFile(filepath.Join(backendPath, "src", "config", "index.js"), configJS); err != nil {
		return err
	}

	// Middleware
	middlewareJS := templates.ReactNodeMiddleware(cfg)
	if err := WriteFile(filepath.Join(backendPath, "src", "middleware", "index.js"), middlewareJS); err != nil {
		return err
	}

	// Routes
	routesJS := templates.ReactNodeRoutes(cfg)
	if err := WriteFile(filepath.Join(backendPath, "src", "routes", "index.js"), routesJS); err != nil {
		return err
	}

	// Database configuration
	if cfg.Database != config.DBNone {
		dbConfig := templates.ReactNodeDatabase(cfg)
		if err := WriteFile(filepath.Join(backendPath, "src", "config", "database.js"), dbConfig); err != nil {
			return err
		}

		// Models
		modelExample := templates.ReactNodeModel(cfg)
		if err := WriteFile(filepath.Join(backendPath, "src", "models", "User.js"), modelExample); err != nil {
			return err
		}
	}

	// Auth routes if auth is enabled
	if cfg.Auth != config.AuthNone {
		authRoutes := templates.ReactNodeAuthRoutes(cfg)
		if err := WriteFile(filepath.Join(backendPath, "src", "routes", "auth.js"), authRoutes); err != nil {
			return err
		}

		authMiddleware := templates.ReactNodeAuthMiddleware(cfg)
		if err := WriteFile(filepath.Join(backendPath, "src", "middleware", "auth.js"), authMiddleware); err != nil {
			return err
		}
	}

	// Testing setup
	if cfg.Testing {
		testConfig := templates.ReactNodeTestConfig(cfg)
		if err := WriteFile(filepath.Join(backendPath, "jest.config.js"), testConfig); err != nil {
			return err
		}

		testExample := templates.ReactNodeTestExample(cfg)
		if err := WriteFile(filepath.Join(backendPath, "src", "__tests__", "server.test.js"), testExample); err != nil {
			return err
		}
	}

	color.Green("  ✓ Backend structure generated")
	return nil
}

func (g *ReactNodeGenerator) generateFrontend(cfg *config.ProjectConfig) error {
	frontendPath := filepath.Join(cfg.OutputPath, "frontend")

	// Package.json
	packageJSON := templates.ReactFrontendPackageJSON(cfg)
	if err := WriteFile(filepath.Join(frontendPath, "package.json"), packageJSON); err != nil {
		return err
	}

	// Vite config
	viteConfig := templates.ReactViteConfig(cfg)
	if err := WriteFile(filepath.Join(frontendPath, "vite.config.js"), viteConfig); err != nil {
		return err
	}

	// HTML entry point
	indexHTML := templates.ReactIndexHTML(cfg)
	if err := WriteFile(filepath.Join(frontendPath, "index.html"), indexHTML); err != nil {
		return err
	}

	// Main.jsx
	mainJSX := templates.ReactMainJSX(cfg)
	if err := WriteFile(filepath.Join(frontendPath, "src", "main.jsx"), mainJSX); err != nil {
		return err
	}

	// App.jsx
	appJSX := templates.ReactAppJSX(cfg)
	if err := WriteFile(filepath.Join(frontendPath, "src", "App.jsx"), appJSX); err != nil {
		return err
	}

	// API client
	apiClient := templates.ReactAPIClient(cfg)
	if err := WriteFile(filepath.Join(frontendPath, "src", "utils", "api.js"), apiClient); err != nil {
		return err
	}

	// Styles
	appCSS := templates.ReactAppCSS(cfg)
	if err := WriteFile(filepath.Join(frontendPath, "src", "App.css"), appCSS); err != nil {
		return err
	}

	// Auth components if auth is enabled
	if cfg.Auth != config.AuthNone {
		loginComponent := templates.ReactLoginComponent(cfg)
		if err := WriteFile(filepath.Join(frontendPath, "src", "components", "Login.jsx"), loginComponent); err != nil {
			return err
		}

		authContext := templates.ReactAuthContext(cfg)
		if err := WriteFile(filepath.Join(frontendPath, "src", "context", "AuthContext.jsx"), authContext); err != nil {
			return err
		}
	}

	// Testing setup
	if cfg.Testing {
		testSetup := templates.ReactTestSetup(cfg)
		if err := WriteFile(filepath.Join(frontendPath, "src", "setupTests.js"), testSetup); err != nil {
			return err
		}

		testExample := templates.ReactTestExample(cfg)
		if err := WriteFile(filepath.Join(frontendPath, "src", "__tests__", "App.test.jsx"), testExample); err != nil {
			return err
		}
	}

	color.Green("  ✓ Frontend structure generated")
	return nil
}

func (g *ReactNodeGenerator) generateRootPackageJSON(cfg *config.ProjectConfig) error {
	rootPackageJSON := templates.ReactNodeRootPackageJSON(cfg)
	return WriteFile(filepath.Join(cfg.OutputPath, "package.json"), rootPackageJSON)
}
