package prompts

import (
	"fmt"

	"github.com/AlecAivazis/survey/v2"
	"github.com/fatih/color"
	"github.com/whyujjwal/stackgen/internal/config"
)

// AskProjectConfig interactively prompts the user for project configuration
func AskProjectConfig(projectName string) (*config.ProjectConfig, error) {
	cfg := &config.ProjectConfig{
		ProjectName: projectName,
		LLMSkills:   true, // Always generate LLM skills files
	}

	// Welcome message
	color.Cyan("🚀 Project Scaffold Agent - Production-Ready Codebases in Minutes\n")
	fmt.Println()

	// If no project name provided, ask for it
	if projectName == "" {
		var namePrompt = &survey.Input{
			Message: "Project name:",
			Help:    "This will be the name of your project directory",
		}
		if err := survey.AskOne(namePrompt, &cfg.ProjectName, survey.WithValidator(survey.Required)); err != nil {
			return nil, err
		}
	}

	// Ask for stack
	var stack string
	stackPrompt := &survey.Select{
		Message: "Choose your tech stack:",
		Options: []string{
			"React + Node/Express - Full-stack JavaScript",
			"FastAPI + React - Python backend with React frontend",
		},
		Help: "Select the technology stack for your project",
	}
	if err := survey.AskOne(stackPrompt, &stack); err != nil {
		return nil, err
	}

	// Map selection to StackType
	switch stack {
	case "React + Node/Express - Full-stack JavaScript":
		cfg.Stack = config.StackReactNode
	case "FastAPI + React - Python backend with React frontend":
		cfg.Stack = config.StackFastAPIReact
	}

	// Ask for database
	var database string
	dbPrompt := &survey.Select{
		Message: "Choose your database:",
		Options: []string{
			"PostgreSQL - Production-ready relational database",
			"MongoDB - Flexible document database",
			"SQLite - Lightweight embedded database",
			"None - No database",
		},
		Default: "PostgreSQL - Production-ready relational database",
	}
	if err := survey.AskOne(dbPrompt, &database); err != nil {
		return nil, err
	}

	switch database {
	case "PostgreSQL - Production-ready relational database":
		cfg.Database = config.DBPostgreSQL
	case "MongoDB - Flexible document database":
		cfg.Database = config.DBMongoDB
	case "SQLite - Lightweight embedded database":
		cfg.Database = config.DBSQLite
	default:
		cfg.Database = config.DBNone
	}

	// Ask for authentication
	var auth string
	authPrompt := &survey.Select{
		Message: "Choose authentication strategy:",
		Options: []string{
			"JWT - JSON Web Tokens",
			"OAuth - Third-party authentication",
			"None - No authentication",
		},
		Default: "JWT - JSON Web Tokens",
	}
	if err := survey.AskOne(authPrompt, &auth); err != nil {
		return nil, err
	}

	switch auth {
	case "JWT - JSON Web Tokens":
		cfg.Auth = config.AuthJWT
	case "OAuth - Third-party authentication":
		cfg.Auth = config.AuthOAuth
	default:
		cfg.Auth = config.AuthNone
	}

	// Ask for additional features
	features := []string{}
	featurePrompt := &survey.MultiSelect{
		Message: "Select additional features:",
		Options: []string{
			"Docker - Containerized development environment",
			"Git - Initialize git repository",
			"Testing - Unit and integration test setup",
			"CI/CD - GitHub Actions workflows",
		},
	}
	if err := survey.AskOne(featurePrompt, &features); err != nil {
		return nil, err
	}

	// Process feature selections
	for _, feature := range features {
		switch feature {
		case "Docker - Containerized development environment":
			cfg.Docker = true
		case "Git - Initialize git repository":
			cfg.Git = true
		case "Testing - Unit and integration test setup":
			cfg.Testing = true
		case "CI/CD - GitHub Actions workflows":
			cfg.CI = true
		}
	}

	// Confirm configuration
	fmt.Println()
	color.Yellow("📋 Configuration Summary:")
	fmt.Printf("  Project: %s\n", cfg.ProjectName)
	fmt.Printf("  Stack: %s\n", config.GetStackConfig(cfg.Stack).Name)
	fmt.Printf("  Database: %s\n", cfg.Database)
	fmt.Printf("  Auth: %s\n", cfg.Auth)
	fmt.Printf("  Docker: %v\n", cfg.Docker)
	fmt.Printf("  Testing: %v\n", cfg.Testing)
	fmt.Printf("  CI/CD: %v\n", cfg.CI)
	fmt.Println()

	confirm := false
	confirmPrompt := &survey.Confirm{
		Message: "Generate project with this configuration?",
		Default: true,
	}
	if err := survey.AskOne(confirmPrompt, &confirm); err != nil {
		return nil, err
	}

	if !confirm {
		return nil, fmt.Errorf("project generation cancelled")
	}

	return cfg, nil
}
