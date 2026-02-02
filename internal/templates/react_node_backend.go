package templates

import (
	"fmt"

	"github.com/whyujjwal/stackgen/internal/config"
)

func ReactNodeBackendPackageJSON(cfg *config.ProjectConfig) string {
	deps := `"express": "^4.18.2",
    "cors": "^2.8.5",
    "dotenv": "^16.3.1",
    "helmet": "^7.1.0"`

	if cfg.Database == config.DBPostgreSQL {
		deps += `,
    "pg": "^8.11.3",
    "sequelize": "^6.35.2"`
	} else if cfg.Database == config.DBMongoDB {
		deps += `,
    "mongoose": "^8.0.3"`
	}

	if cfg.Auth == config.AuthJWT {
		deps += `,
    "jsonwebtoken": "^9.0.2",
    "bcryptjs": "^2.4.3"`
	}

	return fmt.Sprintf(`{
  "name": "%s-backend",
  "version": "1.0.0",
  "main": "src/server.js",
  "type": "module",
  "scripts": {
    "start": "node src/server.js",
    "dev": "nodemon src/server.js",
    "test": "jest"
  },
  "dependencies": {
    %s
  },
  "devDependencies": {
    "nodemon": "^3.0.2"
  }
}`, cfg.ProjectName, deps)
}

func ReactNodeServer(cfg *config.ProjectConfig) string {
	return `import app from './app.js';
import config from './config/index.js';

const PORT = config.port;

app.listen(PORT, () => {
  console.log('Server running on port ' + PORT);
});`
}

func ReactNodeApp(cfg *config.ProjectConfig) string {
	return `import express from 'express';
import cors from 'cors';
import helmet from 'helmet';
import config from './config/index.js';
import routes from './routes/index.js';

const app = express();

app.use(helmet());
app.use(cors(config.cors));
app.use(express.json());

app.get('/health', (req, res) => {
  res.json({ status: 'ok', timestamp: new Date().toISOString() });
});

app.use('/api', routes);

export default app;`
}

func ReactNodeConfig(cfg *config.ProjectConfig) string {
	return `import dotenv from 'dotenv';

dotenv.config();

const config = {
  env: process.env.NODE_ENV || 'development',
  port: process.env.PORT || 5000,
  cors: {
    origin: process.env.CORS_ORIGIN || 'http://localhost:5173',
    credentials: true,
  },
};

export default config;`
}

func ReactNodeMiddleware(cfg *config.ProjectConfig) string {
	return `export const errorHandler = (err, req, res, next) => {
  res.status(500).json({ message: err.message });
};

export const notFound = (req, res, next) => {
  res.status(404).json({ message: 'Not Found' });
};`
}

func ReactNodeRoutes(cfg *config.ProjectConfig) string {
	return `import express from 'express';

const router = express.Router();

export default router;`
}

func ReactNodeDatabase(cfg *config.ProjectConfig) string {
	if cfg.Database == config.DBPostgreSQL {
		return fmt.Sprintf(`import { Sequelize } from 'sequelize';

const sequelize = new Sequelize(
  process.env.DB_NAME || '%s',
  process.env.DB_USER || 'postgres',
  process.env.DB_PASSWORD || 'password',
  {
    host: process.env.DB_HOST || 'localhost',
    dialect: 'postgres',
  }
);

export default sequelize;`, cfg.ProjectName)
	}
	return `import mongoose from 'mongoose';

mongoose.connect(process.env.MONGODB_URI)
  .then(() => console.log('MongoDB connected'))
  .catch(err => console.error('MongoDB error:', err));

export default mongoose;`
}

func ReactNodeModel(cfg *config.ProjectConfig) string {
	return `import { DataTypes } from 'sequelize';
import sequelize from '../config/database.js';

const User = sequelize.define('User', {
  email: {
    type: DataTypes.STRING,
    unique: true,
  },
  name: DataTypes.STRING,
});

export default User;`
}

func ReactNodeAuthRoutes(cfg *config.ProjectConfig) string {
	return `import express from 'express';

const router = express.Router();

router.post('/login', (req, res) => {
  res.json({ message: 'Login endpoint' });
});

export default router;`
}

func ReactNodeAuthMiddleware(cfg *config.ProjectConfig) string {
	return `export const authenticate = (req, res, next) => {
  // Add authentication logic
  next();
};`
}

func ReactNodeTestConfig(cfg *config.ProjectConfig) string {
	return `export default {
  testEnvironment: 'node',
};`
}

func ReactNodeTestExample(cfg *config.ProjectConfig) string {
	return `import request from 'supertest';
import app from '../app.js';

describe('Health Check', () => {
  it('should return OK', async () => {
    const response = await request(app).get('/health');
    expect(response.status).toBe(200);
  });
});`
}
