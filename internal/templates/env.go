package templates

import (
	"fmt"

	"github.com/whyujjwal/stackgen/internal/config"
)

// BackendEnvExample generates backend .env.example
func BackendEnvExample(cfg *config.ProjectConfig) string {
	env := `NODE_ENV=development
PORT=5000
CORS_ORIGIN=http://localhost:5173
`

	// Database config
	switch cfg.Database {
	case config.DBPostgreSQL:
		env += fmt.Sprintf(`
# PostgreSQL Database
DB_HOST=localhost
DB_PORT=5432
DB_NAME=%s
DB_USER=postgres
DB_PASSWORD=password
`, cfg.ProjectName)
	case config.DBMongoDB:
		env += fmt.Sprintf(`
# MongoDB Database
MONGODB_URI=mongodb://localhost:27017/%s
`, cfg.ProjectName)
	case config.DBSQLite:
		env += `
# SQLite Database
DB_PATH=./database.sqlite
`
	}

	// Auth config
	if cfg.Auth == config.AuthJWT {
		env += `
# JWT Authentication
JWT_SECRET=your-secret-key-change-in-production-use-long-random-string
JWT_EXPIRES_IN=7d
`
	}

	return env
}

// FrontendEnvExample generates frontend .env.example
func FrontendEnvExample(cfg *config.ProjectConfig) string {
	return `VITE_API_URL=http://localhost:5000/api
`
}
