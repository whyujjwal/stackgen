package templates

import (
	"fmt"
	"strings"

	"github.com/whyujjwal/stackgen/internal/config"
)

// DockerCompose generates docker-compose.yml
func DockerCompose(cfg *config.ProjectConfig) string {
	services := []string{
		`  backend:
    build:
      context: ./backend
      dockerfile: Dockerfile
    ports:
      - "5000:5000"
    environment:
      - NODE_ENV=development
      - PORT=5000`,
	}

	if cfg.Database != config.DBNone {
		services[0] += "\n    depends_on:\n      - db"
	}

	services[0] += `
    volumes:
      - ./backend:/app
      - /app/node_modules`

	services = append(services, `  frontend:
    build:
      context: ./frontend
      dockerfile: Dockerfile
    ports:
      - "5173:5173"
    volumes:
      - ./frontend:/app
      - /app/node_modules
    depends_on:
      - backend`)

	// Add database service if needed
	if cfg.Database == config.DBPostgreSQL {
		services = append(services, `  db:
    image: postgres:15-alpine
    environment:
      - POSTGRES_USER=postgres
      - POSTGRES_PASSWORD=password
      - POSTGRES_DB=`+cfg.ProjectName+`
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data`)
	} else if cfg.Database == config.DBMongoDB {
		services = append(services, `  db:
    image: mongo:7
    environment:
      - MONGO_INITDB_DATABASE=`+cfg.ProjectName+`
    ports:
      - "27017:27017"
    volumes:
      - mongo_data:/data/db`)
	}

	volumes := ""
	if cfg.Database == config.DBPostgreSQL {
		volumes = "\nvolumes:\n  postgres_data:"
	} else if cfg.Database == config.DBMongoDB {
		volumes = "\nvolumes:\n  mongo_data:"
	}

	return fmt.Sprintf(`version: '3.8'

services:
%s
%s`, strings.Join(services, "\n\n"), volumes)
}

// BackendDockerfile generates backend Dockerfile
func BackendDockerfile(cfg *config.ProjectConfig) string {
	if cfg.Stack == config.StackFastAPIReact {
		return `FROM python:3.11-slim

WORKDIR /app

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY . .

CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "5000", "--reload"]
`
	}

	return `FROM node:20-alpine

WORKDIR /app

COPY package*.json ./
RUN npm install

COPY . .

EXPOSE 5000

CMD ["npm", "run", "dev"]
`
}

// FrontendDockerfile generates frontend Dockerfile
func FrontendDockerfile(cfg *config.ProjectConfig) string {
	return `FROM node:20-alpine

WORKDIR /app

COPY package*.json ./
RUN npm install

COPY . .

EXPOSE 5173

CMD ["npm", "run", "dev"]
`
}

// DockerIgnore generates .dockerignore
func DockerIgnore(cfg *config.ProjectConfig) string {
	return `node_modules
npm-debug.log
.env
.env.local
.git
.gitignore
README.md
.vscode
.idea
*.swp
*.swo
dist
build
coverage
.DS_Store
`
}
