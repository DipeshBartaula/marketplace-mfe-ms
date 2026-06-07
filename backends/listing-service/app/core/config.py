from pydantic_settings import BaseSettings, SettingsConfigDict

class Settings(BaseSettings):
    PORT: int = 8000
    
    INTERNAL_JWT_ISSUER: str = "bff"
    INTERNAL_JWT_AUDIENCE: str = "listing-service"
    INTERNAL_JWT_SECRET: str = "super-secret-default-key-for-local-dev-only"

    model_config = SettingsConfigDict(env_file=".env", env_file_encoding="utf-8")

settings = Settings()
