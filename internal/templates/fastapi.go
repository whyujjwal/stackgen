package templates

import (
	"fmt"
	"strings"

	"github.com/whyujjwal/stackgen/internal/config"
)

// FastAPIRequirements generates requirements.txt
func FastAPIRequirements(cfg *config.ProjectConfig) string {
	reqs := []string{
		"fastapi==0.109.0",
		"uvicorn[standard]==0.27.0",
		"python-dotenv==1.0.0",
		"pydantic==2.5.3",
		"pydantic-settings==2.1.0",
	}

	switch cfg.Database {
	case config.DBPostgreSQL:
		reqs = append(reqs, "sqlalchemy==2.0.25", "psycopg2-binary==2.9.9", "alembic==1.13.1")
	case config.DBMongoDB:
		reqs = append(reqs, "motor==3.3.2", "pymongo==4.6.1")
	case config.DBSQLite:
		reqs = append(reqs, "sqlalchemy==2.0.25", "aiosqlite==0.19.0", "alembic==1.13.1")
	}

	if cfg.Auth == config.AuthJWT {
		reqs = append(reqs, "python-jose[cryptography]==3.3.0", "passlib[bcrypt]==1.7.4", "python-multipart==0.0.6")
	}

	if cfg.Testing {
		reqs = append(reqs, "pytest==7.4.4", "pytest-asyncio==0.23.3", "httpx==0.26.0")
	}

	return strings.Join(reqs, "\n") + "\n"
}

// FastAPIMain generates main.py
func FastAPIMain(cfg *config.ProjectConfig) string {
	imports := []string{
		"from fastapi import FastAPI",
		"from fastapi.middleware.cors import CORSMiddleware",
		"from app.config import settings",
		"from app.api.routes import health",
	}

	if cfg.Auth != config.AuthNone {
		imports = append(imports, "from app.api.routes import auth")
	}

	routers := []string{
		`app.include_router(health.router, prefix="/api", tags=["health"])`,
	}

	if cfg.Auth != config.AuthNone {
		routers = append(routers, `app.include_router(auth.router, prefix="/api/auth", tags=["auth"])`)
	}

	return fmt.Sprintf(`%s

app = FastAPI(
    title="%s API",
    version="1.0.0",
    description="Backend API for %s"
)

# CORS middleware
app.add_middleware(
    CORSMiddleware,
    allow_origins=settings.cors_origins,
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# Routes
%s

@app.get("/")
async def root():
    return {"message": "Welcome to %s API"}

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=5000)
`, strings.Join(imports, "\n"), cfg.ProjectName, cfg.ProjectName,
		strings.Join(routers, "\n"), cfg.ProjectName)
}

// FastAPIConfig generates config.py
func FastAPIConfig(cfg *config.ProjectConfig) string {
	dbConfig := ""
	if cfg.Database == config.DBPostgreSQL {
		dbConfig = `
    # Database
    database_url: str = "postgresql://postgres:password@localhost:5432/` + cfg.ProjectName + `"`
	} else if cfg.Database == config.DBMongoDB {
		dbConfig = `
    # Database
    mongodb_url: str = "mongodb://localhost:27017/` + cfg.ProjectName + `"`
	} else if cfg.Database == config.DBSQLite {
		dbConfig = `
    # Database
    database_url: str = "sqlite:///./database.db"`
	}

	authConfig := ""
	if cfg.Auth == config.AuthJWT {
		authConfig = `
    # JWT
    secret_key: str = "your-secret-key-change-in-production"
    algorithm: str = "HS256"
    access_token_expire_minutes: int = 60 * 24 * 7  # 7 days`
	}

	return fmt.Sprintf(`from pydantic_settings import BaseSettings
from typing import List

class Settings(BaseSettings):
    # App
    app_name: str = "%s"
    environment: str = "development"

    # CORS
    cors_origins: List[str] = ["http://localhost:5173"]%s%s

    class Config:
        env_file = ".env"
        case_sensitive = False

settings = Settings()
`, cfg.ProjectName, dbConfig, authConfig)
}

// FastAPIHealthRoute generates health check route
func FastAPIHealthRoute(cfg *config.ProjectConfig) string {
	return `from fastapi import APIRouter
from datetime import datetime

router = APIRouter()

@router.get("/health")
async def health_check():
    return {
        "status": "ok",
        "timestamp": datetime.now().isoformat()
    }
`
}

// FastAPIDatabase generates database configuration
func FastAPIDatabase(cfg *config.ProjectConfig) string {
	if cfg.Database == config.DBMongoDB {
		return `from motor.motor_asyncio import AsyncIOMotorClient
from app.config import settings

client = AsyncIOMotorClient(settings.mongodb_url)
database = client.get_database()

async def get_database():
    return database
`
	}

	// SQLAlchemy for PostgreSQL/SQLite
	return `from sqlalchemy import create_engine
from sqlalchemy.ext.declarative import declarative_base
from sqlalchemy.orm import sessionmaker
from app.config import settings

engine = create_engine(settings.database_url)
SessionLocal = sessionmaker(autocommit=False, autoflush=False, bind=engine)

Base = declarative_base()

def get_db():
    db = SessionLocal()
    try:
        yield db
    finally:
        db.close()
`
}

// FastAPIModel generates example model
func FastAPIModel(cfg *config.ProjectConfig) string {
	if cfg.Database == config.DBMongoDB {
		return `from pydantic import BaseModel, EmailStr
from typing import Optional
from datetime import datetime

class UserBase(BaseModel):
    email: EmailStr
    name: str

class UserCreate(UserBase):
    password: str

class User(UserBase):
    id: str
    created_at: datetime

    class Config:
        from_attributes = True
`
	}

	// SQLAlchemy model
	return `from sqlalchemy import Column, Integer, String, DateTime
from sqlalchemy.sql import func
from app.db.database import Base

class User(Base):
    __tablename__ = "users"

    id = Column(Integer, primary_key=True, index=True)
    email = Column(String, unique=True, index=True, nullable=False)
    hashed_password = Column(String, nullable=False)
    name = Column(String, nullable=False)
    created_at = Column(DateTime(timezone=True), server_default=func.now())

# Pydantic schemas
from pydantic import BaseModel, EmailStr

class UserBase(BaseModel):
    email: EmailStr
    name: str

class UserCreate(UserBase):
    password: str

class UserResponse(UserBase):
    id: int

    class Config:
        from_attributes = True
`
}

// FastAPIAuthRoute generates auth routes
func FastAPIAuthRoute(cfg *config.ProjectConfig) string {
	return `from fastapi import APIRouter, Depends, HTTPException, status
from fastapi.security import OAuth2PasswordBearer, OAuth2PasswordRequestForm
from sqlalchemy.orm import Session
from datetime import datetime, timedelta
from jose import JWTError, jwt
from passlib.context import CryptContext
from app.db.database import get_db
from app.models.user import User, UserCreate, UserResponse
from app.config import settings

router = APIRouter()

# Password hashing
pwd_context = CryptContext(schemes=["bcrypt"], deprecated="auto")
oauth2_scheme = OAuth2PasswordBearer(tokenUrl="api/auth/login")

def verify_password(plain_password, hashed_password):
    return pwd_context.verify(plain_password, hashed_password)

def get_password_hash(password):
    return pwd_context.hash(password)

def create_access_token(data: dict):
    to_encode = data.copy()
    expire = datetime.utcnow() + timedelta(minutes=settings.access_token_expire_minutes)
    to_encode.update({"exp": expire})
    encoded_jwt = jwt.encode(to_encode, settings.secret_key, algorithm=settings.algorithm)
    return encoded_jwt

@router.post("/register", response_model=UserResponse)
async def register(user: UserCreate, db: Session = Depends(get_db)):
    # Check if user exists
    db_user = db.query(User).filter(User.email == user.email).first()
    if db_user:
        raise HTTPException(
            status_code=status.HTTP_400_BAD_REQUEST,
            detail="Email already registered"
        )

    # Create user
    hashed_password = get_password_hash(user.password)
    db_user = User(
        email=user.email,
        name=user.name,
        hashed_password=hashed_password
    )
    db.add(db_user)
    db.commit()
    db.refresh(db_user)

    return db_user

@router.post("/login")
async def login(form_data: OAuth2PasswordRequestForm = Depends(), db: Session = Depends(get_db)):
    # Authenticate user
    user = db.query(User).filter(User.email == form_data.username).first()
    if not user or not verify_password(form_data.password, user.hashed_password):
        raise HTTPException(
            status_code=status.HTTP_401_UNAUTHORIZED,
            detail="Incorrect email or password",
            headers={"WWW-Authenticate": "Bearer"},
        )

    # Create access token
    access_token = create_access_token(data={"sub": user.email})
    return {
        "access_token": access_token,
        "token_type": "bearer",
        "user": {
            "id": user.id,
            "email": user.email,
            "name": user.name
        }
    }
`
}

// FastAPIAuthUtils generates auth utilities
func FastAPIAuthUtils(cfg *config.ProjectConfig) string {
	return `from fastapi import Depends, HTTPException, status
from fastapi.security import OAuth2PasswordBearer
from jose import JWTError, jwt
from sqlalchemy.orm import Session
from app.config import settings
from app.db.database import get_db
from app.models.user import User

oauth2_scheme = OAuth2PasswordBearer(tokenUrl="api/auth/login")

async def get_current_user(token: str = Depends(oauth2_scheme), db: Session = Depends(get_db)):
    credentials_exception = HTTPException(
        status_code=status.HTTP_401_UNAUTHORIZED,
        detail="Could not validate credentials",
        headers={"WWW-Authenticate": "Bearer"},
    )

    try:
        payload = jwt.decode(token, settings.secret_key, algorithms=[settings.algorithm])
        email: str = payload.get("sub")
        if email is None:
            raise credentials_exception
    except JWTError:
        raise credentials_exception

    user = db.query(User).filter(User.email == email).first()
    if user is None:
        raise credentials_exception

    return user
`
}

// FastAPITestMain generates test file
func FastAPITestMain(cfg *config.ProjectConfig) string {
	return `from fastapi.testclient import TestClient
from app.main import app

client = TestClient(app)

def test_root():
    response = client.get("/")
    assert response.status_code == 200
    assert "message" in response.json()

def test_health_check():
    response = client.get("/api/health")
    assert response.status_code == 200
    assert response.json()["status"] == "ok"
`
}
