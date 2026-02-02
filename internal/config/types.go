package config

// ProjectConfig represents the complete configuration for a project scaffold
type ProjectConfig struct {
	ProjectName  string
	Stack        StackType
	Database     DatabaseType
	Auth         AuthType
	Docker       bool
	Git          bool
	Testing      bool
	CI           bool
	LLMSkills    bool
	OutputPath   string
}

// StackType represents the technology stack choice
type StackType string

const (
	StackReactNode    StackType = "react-node"
	StackReactExpress StackType = "react-express"
	StackFastAPIReact StackType = "fastapi-react"
	StackNextJS       StackType = "nextjs"
)

// DatabaseType represents the database choice
type DatabaseType string

const (
	DBNone       DatabaseType = "none"
	DBPostgreSQL DatabaseType = "postgresql"
	DBMySQL      DatabaseType = "mysql"
	DBMongoDB    DatabaseType = "mongodb"
	DBSQLite     DatabaseType = "sqlite"
)

// AuthType represents the authentication strategy
type AuthType string

const (
	AuthNone     AuthType = "none"
	AuthJWT      AuthType = "jwt"
	AuthOAuth    AuthType = "oauth"
	AuthPassport AuthType = "passport"
	AuthAuth0    AuthType = "auth0"
)

// StackConfig contains metadata about a specific stack
type StackConfig struct {
	Name        string
	Description string
	Backend     BackendInfo
	Frontend    FrontendInfo
	Supported   SupportedFeatures
}

// BackendInfo contains backend framework information
type BackendInfo struct {
	Language  string
	Framework string
	Runtime   string
}

// FrontendInfo contains frontend framework information
type FrontendInfo struct {
	Framework  string
	BuildTool  string
	DevServer  string
}

// SupportedFeatures tracks what features are supported for this stack
type SupportedFeatures struct {
	Databases []DatabaseType
	AuthTypes []AuthType
	Docker    bool
	Testing   bool
}

// GetStackConfig returns the configuration for a given stack
func GetStackConfig(stack StackType) StackConfig {
	configs := map[StackType]StackConfig{
		StackReactNode: {
			Name:        "React + Node/Express",
			Description: "Full-stack JavaScript application with React frontend and Express backend",
			Backend: BackendInfo{
				Language:  "JavaScript/TypeScript",
				Framework: "Express",
				Runtime:   "Node.js",
			},
			Frontend: FrontendInfo{
				Framework:  "React",
				BuildTool:  "Vite",
				DevServer:  "Vite Dev Server",
			},
			Supported: SupportedFeatures{
				Databases: []DatabaseType{DBPostgreSQL, DBMySQL, DBMongoDB, DBSQLite},
				AuthTypes: []AuthType{AuthJWT, AuthPassport, AuthOAuth, AuthAuth0},
				Docker:    true,
				Testing:   true,
			},
		},
		StackFastAPIReact: {
			Name:        "FastAPI + React",
			Description: "Python backend with FastAPI and React frontend",
			Backend: BackendInfo{
				Language:  "Python",
				Framework: "FastAPI",
				Runtime:   "Python 3.11+",
			},
			Frontend: FrontendInfo{
				Framework:  "React",
				BuildTool:  "Vite",
				DevServer:  "Vite Dev Server",
			},
			Supported: SupportedFeatures{
				Databases: []DatabaseType{DBPostgreSQL, DBMySQL, DBMongoDB, DBSQLite},
				AuthTypes: []AuthType{AuthJWT, AuthOAuth},
				Docker:    true,
				Testing:   true,
			},
		},
	}

	return configs[stack]
}

// ValidateConfig checks if the configuration is valid
func (c *ProjectConfig) Validate() error {
	// Add validation logic here
	return nil
}
