package templates

import (
	"fmt"

	"github.com/whyujjwal/stackgen/internal/config"
)

func ReactFrontendPackageJSON(cfg *config.ProjectConfig) string {
	return fmt.Sprintf(`{
  "name": "%s-frontend",
  "version": "1.0.0",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "vite build",
    "preview": "vite preview",
    "test": "vitest"
  },
  "dependencies": {
    "react": "^18.2.0",
    "react-dom": "^18.2.0",
    "axios": "^1.6.2"
  },
  "devDependencies": {
    "@vitejs/plugin-react": "^4.2.1",
    "vite": "^5.0.8",
    "eslint": "^8.55.0"
  }
}`, cfg.ProjectName)
}

func ReactViteConfig(cfg *config.ProjectConfig) string {
	return `import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:5000',
        changeOrigin: true,
      },
    },
  },
});`
}

func ReactIndexHTML(cfg *config.ProjectConfig) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>%s</title>
  </head>
  <body>
    <div id="root"></div>
    <script type="module" src="/src/main.jsx"></script>
  </body>
</html>`, cfg.ProjectName)
}

func ReactMainJSX(cfg *config.ProjectConfig) string {
	return `import React from 'react';
import ReactDOM from 'react-dom/client';
import App from './App.jsx';
import './App.css';

ReactDOM.createRoot(document.getElementById('root')).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>
);`
}

func ReactAppJSX(cfg *config.ProjectConfig) string {
	return fmt.Sprintf(`import { useState, useEffect } from 'react';
import './App.css';
import api from './utils/api';

function App() {
  const [health, setHealth] = useState(null);

  useEffect(() => {
    api.get('/health')
      .then(response => setHealth(response.data))
      .catch(error => console.error('Health check failed:', error));
  }, []);

  return (
    <div className="App">
      <header className="App-header">
        <h1>%s</h1>
        <p>Production-ready scaffold from Project Scaffold Agent</p>
        {health && (
          <div className="health-status">
            <p>Backend Status: {health.status}</p>
          </div>
        )}
      </header>
    </div>
  );
}

export default App;`, cfg.ProjectName)
}

func ReactAPIClient(cfg *config.ProjectConfig) string {
	return `import axios from 'axios';

const api = axios.create({
  baseURL: '/api',
  headers: {
    'Content-Type': 'application/json',
  },
});

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = 'Bearer ' + token;
  }
  return config;
});

export default api;`
}

func ReactAppCSS(cfg *config.ProjectConfig) string {
	return `body {
  margin: 0;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif;
}

.App {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
}

.App-header {
  text-align: center;
  padding: 2rem;
}

.health-status {
  margin-top: 2rem;
  padding: 1rem 2rem;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 10px;
}`
}

func ReactLoginComponent(cfg *config.ProjectConfig) string {
	return `import { useState } from 'react';

function Login() {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');

  return (
    <div>
      <h2>Login</h2>
      <form>
        <input
          type="email"
          placeholder="Email"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
        />
        <input
          type="password"
          placeholder="Password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
        />
        <button type="submit">Login</button>
      </form>
    </div>
  );
}

export default Login;`
}

func ReactAuthContext(cfg *config.ProjectConfig) string {
	return `import { createContext, useContext, useState } from 'react';

const AuthContext = createContext();

export const useAuth = () => useContext(AuthContext);

export const AuthProvider = ({ children }) => {
  const [user, setUser] = useState(null);
  
  const login = (userData, token) => {
    setUser(userData);
    localStorage.setItem('token', token);
  };
  
  const logout = () => {
    setUser(null);
    localStorage.removeItem('token');
  };

  return (
    <AuthContext.Provider value={{ user, login, logout }}>
      {children}
    </AuthContext.Provider>
  );
};`
}

func ReactTestSetup(cfg *config.ProjectConfig) string {
	return `import { expect, afterEach } from 'vitest';
import { cleanup } from '@testing-library/react';

afterEach(() => {
  cleanup();
});`
}

func ReactTestExample(cfg *config.ProjectConfig) string {
	return `import { render, screen } from '@testing-library/react';
import App from '../App';

test('renders app', () => {
  render(<App />);
});`
}

func ReactNodeRootPackageJSON(cfg *config.ProjectConfig) string {
	return fmt.Sprintf(`{
  "name": "%s",
  "version": "1.0.0",
  "private": true,
  "scripts": {
    "install:all": "cd backend && npm install && cd ../frontend && npm install",
    "dev": "concurrently \\"npm run dev:backend\\" \\"npm run dev:frontend\\"",
    "dev:backend": "cd backend && npm run dev",
    "dev:frontend": "cd frontend && npm run dev"
  },
  "devDependencies": {
    "concurrently": "^8.2.2"
  }
}`, cfg.ProjectName)
}
