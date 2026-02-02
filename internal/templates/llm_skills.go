package templates

import (
	"fmt"

	"github.com/whyujjwal/stackgen/internal/config"
)

// LLMProjectOverview generates project overview for LLMs
func LLMProjectOverview(cfg *config.ProjectConfig) string {
	stackInfo := config.GetStackConfig(cfg.Stack)
	return fmt.Sprintf(`# Project Overview: %s

This is a production-ready, scalable web application scaffold.

## Stack
- Frontend: %s
- Backend: %s
- Database: %s
- Authentication: %s

## Features
- Production-ready architecture
- Security best practices
- Docker support
- Testing infrastructure
- AI-friendly documentation

See ARCHITECTURE.md for detailed information.
`, cfg.ProjectName, stackInfo.Frontend.Framework, stackInfo.Backend.Framework, cfg.Database, cfg.Auth)
}

// LLMArchitecture generates architecture documentation
func LLMArchitecture(cfg *config.ProjectConfig) string {
	return fmt.Sprintf(`# Architecture Guide for %s

This document describes the architecture and design decisions.

## Technology Stack
See PROJECT_OVERVIEW.md for stack details.

## Directory Structure
- backend/ - Server-side code
- frontend/ - Client-side code
- .ai/ - LLM navigation files

## Key Patterns
- Separation of concerns
- RESTful API design
- Component-based frontend
- Environment-based configuration

For detailed guides, see COMMON_TASKS.md.
`, cfg.ProjectName)
}

// LLMNavigation generates navigation guide
func LLMNavigation(cfg *config.ProjectConfig) string {
	return fmt.Sprintf(`# Navigation Guide for %s

## Quick Reference

### Frontend
- src/App.jsx - Main application component
- src/utils/api.js - API client

### Backend
- src/server.js or app/main.py - Application entry point
- src/routes/ or app/api/routes/ - API endpoints

### Configuration
- backend/.env - Backend environment variables
- frontend/.env - Frontend environment variables

See COMMON_TASKS.md for step-by-step guides.
`, cfg.ProjectName)
}

// LLMCommonTasks generates common tasks guide
func LLMCommonTasks(cfg *config.ProjectConfig) string {
	return `# Common Tasks Guide

## Adding an API Endpoint
1. Create route file in backend/src/routes/ or backend/app/api/routes/
2. Implement the endpoint logic
3. Register the route in the main router
4. Test with curl or Postman

## Adding a React Component
1. Create component file in frontend/src/components/
2. Import in parent component
3. Use the component in JSX

## Environment Variables
1. Add to .env file
2. Add to .env.example with placeholder
3. Access in code via process.env or import.meta.env

## Running Tests
- Backend: cd backend && npm test (or pytest)
- Frontend: cd frontend && npm test

## Docker Commands
- Start: docker-compose up
- Stop: docker-compose down
- Rebuild: docker-compose up --build
`
}

// LLMSecurity generates security guidelines
func LLMSecurity(cfg *config.ProjectConfig) string {
	return `# Security Best Practices

## Environment Variables
- Never commit .env files
- Use strong secrets in production
- Different values for dev/prod

## Authentication
- Passwords are hashed
- Tokens have expiration
- Use HTTPS in production

## Input Validation
- Validate all user input
- Use ORM to prevent SQL injection
- Sanitize data before processing

## Production Checklist
- [ ] Change default passwords
- [ ] Generate strong JWT_SECRET
- [ ] Set NODE_ENV=production
- [ ] Enable HTTPS
- [ ] Configure CORS properly
- [ ] Enable rate limiting
- [ ] Set up monitoring

## Common Vulnerabilities
- SQL Injection: Use ORM, never raw SQL with user input
- XSS: React escapes by default, sanitize input
- CSRF: Use SameSite cookies
- Authentication Bypass: Validate tokens on every request

## Dependencies
Keep dependencies updated:
- npm audit && npm audit fix
- Regularly update packages
`
}
