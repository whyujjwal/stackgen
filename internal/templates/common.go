package templates

import (
	"fmt"
	"strings"

	"github.com/whyujjwal/stackgen/internal/config"
)

// ProjectReadme generates main README.md
func ProjectReadme(cfg *config.ProjectConfig) string {
	stackInfo := config.GetStackConfig(cfg.Stack)

	installCmd := ""
	runCmd := ""

	if cfg.Docker {
		installCmd = "```bash\n# Using Docker (recommended)\ndocker-compose up\n```"
		runCmd = "The application will be available at:\n- Frontend: http://localhost:5173\n- Backend: http://localhost:5000\n- Database: localhost:5432 (PostgreSQL) or localhost:27017 (MongoDB)"
	} else {
		if cfg.Stack == config.StackReactNode {
			installCmd = "```bash\n# Install dependencies\nnpm run install:all\n\n# Or manually:\ncd backend && npm install\ncd ../frontend && npm install\n```"
			runCmd = "```bash\n# Run both frontend and backend\nnpm run dev\n\n# Or run separately:\nnpm run dev:backend  # Runs on port 5000\nnpm run dev:frontend # Runs on port 5173\n```"
		} else {
			installCmd = "```bash\n# Backend\ncd backend\npython -m venv venv\nsource venv/bin/activate  # On Windows: venv\\Scripts\\activate\npip install -r requirements.txt\n\n# Frontend\ncd frontend\nnpm install\n```"
			runCmd = "```bash\n# Terminal 1 - Backend\ncd backend\nsource venv/bin/activate\nuvicorn app.main:app --reload --port 5000\n\n# Terminal 2 - Frontend\ncd frontend\nnpm run dev\n```"
		}
	}

	features := []string{}
	if cfg.Database != config.DBNone {
		features = append(features, fmt.Sprintf("- 🗄️ **Database**: %s with ORM", cfg.Database))
	}
	if cfg.Auth != config.AuthNone {
		features = append(features, fmt.Sprintf("- 🔐 **Authentication**: %s", cfg.Auth))
	}
	if cfg.Docker {
		features = append(features, "- 🐳 **Docker**: Fully containerized development environment")
	}
	if cfg.Testing {
		features = append(features, "- 🧪 **Testing**: Unit and integration test setup")
	}
	if cfg.CI {
		features = append(features, "- ⚙️ **CI/CD**: GitHub Actions workflows")
	}
	features = append(features, "- 🤖 **AI-Friendly**: LLM navigation metadata in `.ai/` directory")

	dbSection := ""
	if cfg.Database != config.DBNone {
		dbSection = fmt.Sprintf("\n### Database Setup\n\nMake sure %s is running:\n\n", cfg.Database)
		if cfg.Docker {
			dbSection += "```bash\n# Database is included in docker-compose\ndocker-compose up db\n```"
		} else if cfg.Database == config.DBPostgreSQL {
			dbSection += "```bash\n# Using Homebrew (macOS)\nbrew install postgresql\nbrew services start postgresql\n\n# Or using Docker\ndocker run --name postgres -e POSTGRES_PASSWORD=password -p 5432:5432 -d postgres\n```"
		} else if cfg.Database == config.DBMongoDB {
			dbSection += "```bash\n# Using Homebrew (macOS)\nbrew tap mongodb/brew\nbrew install mongodb-community\nbrew services start mongodb-community\n\n# Or using Docker\ndocker run --name mongo -p 27017:27017 -d mongo\n```"
		}
	}

	// Build the README using string concatenation
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("# %s\n\n", cfg.ProjectName))
	sb.WriteString("A production-ready, scalable web application scaffold generated with [Project Scaffold Agent](https://github.com/whyujjwal/stackgen).\n\n")
	sb.WriteString("## 🚀 Tech Stack\n\n")
	sb.WriteString(fmt.Sprintf("- **Frontend**: %s with %s\n", stackInfo.Frontend.Framework, stackInfo.Frontend.BuildTool))
	sb.WriteString(fmt.Sprintf("- **Backend**: %s (%s)\n", stackInfo.Backend.Framework, stackInfo.Backend.Language))
	if cfg.Database != config.DBNone {
		sb.WriteString(fmt.Sprintf("- **Database**: %s\n", cfg.Database))
	}
	sb.WriteString("\n## ✨ Features\n\n")
	for _, f := range features {
		sb.WriteString(f + "\n")
	}
	sb.WriteString("\n## 📁 Project Structure\n\n")
	sb.WriteString("```\n")
	sb.WriteString(".\n")
	sb.WriteString(fmt.Sprintf("├── backend/           # %s backend\n", stackInfo.Backend.Framework))
	sb.WriteString(fmt.Sprintf("├── frontend/          # %s frontend\n", stackInfo.Frontend.Framework))
	sb.WriteString("├── .ai/               # LLM navigation files\n")
	if cfg.Docker {
		sb.WriteString("├── docker-compose.yml # Docker configuration\n")
	} else {
		sb.WriteString("├── docker-compose.yml # Docker configuration (optional)\n")
	}
	sb.WriteString("└── README.md          # This file\n")
	sb.WriteString("```\n\n")
	sb.WriteString("## 🛠️ Setup\n\n")
	sb.WriteString("### Prerequisites\n\n")
	if cfg.Docker {
		sb.WriteString("- Docker and Docker Compose\n")
		sb.WriteString("- (Optional) Node.js and npm if running without Docker\n")
	} else if cfg.Stack == config.StackReactNode {
		sb.WriteString("- Node.js 18+ and npm\n")
	} else {
		sb.WriteString("- Node.js 18+ and npm\n")
		sb.WriteString("- Python 3.11+\n")
	}
	sb.WriteString("\n### Installation\n\n")
	sb.WriteString(installCmd + "\n")
	sb.WriteString(dbSection)
	sb.WriteString("\n### Running the Application\n\n")
	sb.WriteString(runCmd + "\n\n")
	if cfg.Database != config.DBNone && !cfg.Docker {
		sb.WriteString("\nUpdate the database connection in `backend/.env` if using non-default settings.\n")
	}
	sb.WriteString("\n## 🧪 Testing\n\n")
	sb.WriteString("```bash\n")
	sb.WriteString("# Backend tests\n")
	sb.WriteString("cd backend\n")
	if cfg.Stack == config.StackReactNode {
		sb.WriteString("npm test\n")
	} else {
		sb.WriteString("pytest\n")
	}
	sb.WriteString("\n# Frontend tests\n")
	sb.WriteString("cd frontend\n")
	sb.WriteString("npm test\n")
	sb.WriteString("```\n\n")
	sb.WriteString("## 📚 Documentation\n\n")
	sb.WriteString("This project includes comprehensive documentation for AI-assisted development:\n\n")
	sb.WriteString("- **[.ai/PROJECT_OVERVIEW.md](.ai/PROJECT_OVERVIEW.md)** - High-level project summary\n")
	sb.WriteString("- **[.ai/ARCHITECTURE.md](.ai/ARCHITECTURE.md)** - Architecture and design decisions\n")
	sb.WriteString("- **[.ai/NAVIGATION.md](.ai/NAVIGATION.md)** - Code navigation guide\n")
	sb.WriteString("- **[.ai/COMMON_TASKS.md](.ai/COMMON_TASKS.md)** - Step-by-step task guides\n")
	sb.WriteString("- **[.ai/SECURITY.md](.ai/SECURITY.md)** - Security best practices\n\n")
	sb.WriteString("## 🔐 Environment Variables\n\n")
	sb.WriteString("Copy the example environment files and update with your values:\n\n")
	sb.WriteString("```bash\n")
	sb.WriteString("cp backend/.env.example backend/.env\n")
	sb.WriteString("cp frontend/.env.example frontend/.env\n")
	sb.WriteString("```\n\n")
	sb.WriteString("See the `.env.example` files for required variables.\n\n")
	sb.WriteString("## 🚢 Deployment\n\n")
	sb.WriteString("### Production Build\n\n")
	sb.WriteString("```bash\n")
	sb.WriteString("# Frontend\n")
	sb.WriteString("cd frontend\n")
	sb.WriteString("npm run build\n\n")
	sb.WriteString("# The build output will be in frontend/dist/\n")
	sb.WriteString("```\n\n")
	sb.WriteString("### Deployment Options\n\n")
	sb.WriteString("- **Frontend**: Deploy to Vercel, Netlify, or serve from backend\n")
	lang := "Node.js"
	if cfg.Stack == config.StackFastAPIReact {
		lang = "Python"
	}
	sb.WriteString(fmt.Sprintf("- **Backend**: Deploy to Railway, Render, AWS, or any %s hosting\n", lang))
	sb.WriteString("- **Database**: Use managed database services (AWS RDS, MongoDB Atlas, etc.)\n\n")
	sb.WriteString("## 📝 API Documentation\n\n")
	sb.WriteString("Once the backend is running, visit:\n")
	sb.WriteString("- Swagger UI: http://localhost:5000/docs (FastAPI only)\n")
	sb.WriteString("- Health Check: http://localhost:5000/api/health\n\n")
	sb.WriteString("## 🤝 Contributing\n\n")
	sb.WriteString("This project was generated as a starter template. Feel free to modify and extend it for your needs.\n\n")
	sb.WriteString("## 📄 License\n\n")
	sb.WriteString("MIT\n\n")
	sb.WriteString("---\n\n")
	sb.WriteString("Generated with ❤️ by [Project Scaffold Agent](https://github.com/whyujjwal/stackgen)\n")

	return sb.String()
}

// GitIgnore generates .gitignore
func GitIgnore(cfg *config.ProjectConfig) string {
	return `# Dependencies
node_modules/
venv/
__pycache__/
*.pyc
*.pyo
*.pyd

# Environment
.env
.env.local
.env.*.local

# Build output
dist/
build/
*.egg-info/

# IDE
.vscode/
.idea/
*.swp
*.swo
*~

# OS
.DS_Store
Thumbs.db

# Testing
coverage/
.coverage
*.cover
.pytest_cache/

# Database
*.sqlite
*.db

# Logs
*.log
npm-debug.log*
yarn-debug.log*
yarn-error.log*
`
}

// GitHubActionsWorkflow generates CI workflow
func GitHubActionsWorkflow(cfg *config.ProjectConfig) string {
	backendTest := ""
	if cfg.Stack == config.StackReactNode {
		backendTest = `      - name: Test Backend
        run: |
          cd backend
          npm test`
	} else {
		backendTest = `      - name: Test Backend
        run: |
          cd backend
          pip install -r requirements.txt
          pytest`
	}

	pythonSetup := ""
	if cfg.Stack == config.StackFastAPIReact {
		pythonSetup = `
      - name: Setup Python
        uses: actions/setup-python@v4
        with:
          python-version: '3.11'`
	}

	return fmt.Sprintf(`name: CI

on:
  push:
    branches: [ main, develop ]
  pull_request:
    branches: [ main, develop ]

jobs:
  test:
    runs-on: ubuntu-latest

    steps:
      - uses: actions/checkout@v3

      - name: Setup Node.js
        uses: actions/setup-node@v3
        with:
          node-version: '20'
%s

      - name: Install Backend Dependencies
        run: |
          cd backend
          npm install

      - name: Install Frontend Dependencies
        run: |
          cd frontend
          npm install

%s

      - name: Test Frontend
        run: |
          cd frontend
          npm test

      - name: Build Frontend
        run: |
          cd frontend
          npm run build
`, pythonSetup, backendTest)
}
