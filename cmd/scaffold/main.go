package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/whyujjwal/stackgen/internal/config"
	"github.com/whyujjwal/stackgen/internal/generator"
	"github.com/whyujjwal/stackgen/internal/prompts"
)

var (
	version = "1.0.0"

	// Flags
	stackFlag    string
	dbFlag       string
	authFlag     string
	dockerFlag   bool
	gitFlag      bool
	testingFlag  bool
	ciFlag       bool
	skipPrompts  bool
)

var rootCmd = &cobra.Command{
	Use:   "scaffold",
	Short: "Project Scaffold Agent - Generate production-ready codebases",
	Long: `Project Scaffold Agent generates clean, scalable, production-ready
project scaffolds tailored to your tech stack preferences.

Features:
  - Multiple tech stacks (React + Node, FastAPI + React)
  - Database support (PostgreSQL, MongoDB, SQLite)
  - Authentication (JWT, OAuth)
  - Docker support
  - AI-friendly navigation files
  - Security best practices`,
	Version: version,
}

var initCmd = &cobra.Command{
	Use:   "init [project-name]",
	Short: "Initialize a new project",
	Long: `Initialize a new project with interactive prompts or command-line flags.

Examples:
  scaffold init my-project
  scaffold init my-project --stack=react-node --db=postgresql
  scaffold init my-project --skip-prompts --stack=fastapi-react --docker`,
	Args: cobra.MaximumNArgs(1),
	Run:  runInit,
}

func init() {
	// Add flags to init command
	initCmd.Flags().StringVar(&stackFlag, "stack", "", "Tech stack (react-node, fastapi-react)")
	initCmd.Flags().StringVar(&dbFlag, "db", "", "Database (postgresql, mongodb, sqlite, none)")
	initCmd.Flags().StringVar(&authFlag, "auth", "", "Authentication (jwt, oauth, none)")
	initCmd.Flags().BoolVar(&dockerFlag, "docker", false, "Include Docker configuration")
	initCmd.Flags().BoolVar(&gitFlag, "git", true, "Initialize git repository")
	initCmd.Flags().BoolVar(&testingFlag, "testing", true, "Include testing setup")
	initCmd.Flags().BoolVar(&ciFlag, "ci", false, "Include CI/CD configuration")
	initCmd.Flags().BoolVar(&skipPrompts, "skip-prompts", false, "Skip interactive prompts (use flags only)")

	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) {
	var projectName string
	if len(args) > 0 {
		projectName = args[0]
	}

	var cfg *config.ProjectConfig
	var err error

	if skipPrompts {
		// Use flags only
		cfg, err = buildConfigFromFlags(projectName)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	} else {
		// Interactive prompts
		cfg, err = prompts.AskProjectConfig(projectName)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Invalid configuration: %v\n", err)
		os.Exit(1)
	}

	// Generate project
	gen := generator.NewProjectGenerator()
	if err := gen.Generate(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Error generating project: %v\n", err)
		os.Exit(1)
	}
}

func buildConfigFromFlags(projectName string) (*config.ProjectConfig, error) {
	if projectName == "" {
		return nil, fmt.Errorf("project name is required when using --skip-prompts")
	}

	cfg := &config.ProjectConfig{
		ProjectName: projectName,
		Docker:      dockerFlag,
		Git:         gitFlag,
		Testing:     testingFlag,
		CI:          ciFlag,
		LLMSkills:   true,
	}

	// Parse stack
	switch stackFlag {
	case "react-node", "react-express":
		cfg.Stack = config.StackReactNode
	case "fastapi-react":
		cfg.Stack = config.StackFastAPIReact
	case "":
		return nil, fmt.Errorf("--stack is required when using --skip-prompts")
	default:
		return nil, fmt.Errorf("unknown stack: %s", stackFlag)
	}

	// Parse database
	switch dbFlag {
	case "postgresql":
		cfg.Database = config.DBPostgreSQL
	case "mongodb":
		cfg.Database = config.DBMongoDB
	case "sqlite":
		cfg.Database = config.DBSQLite
	case "none", "":
		cfg.Database = config.DBNone
	default:
		return nil, fmt.Errorf("unknown database: %s", dbFlag)
	}

	// Parse auth
	switch authFlag {
	case "jwt":
		cfg.Auth = config.AuthJWT
	case "oauth":
		cfg.Auth = config.AuthOAuth
	case "none", "":
		cfg.Auth = config.AuthNone
	default:
		return nil, fmt.Errorf("unknown auth: %s", authFlag)
	}

	return cfg, nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
