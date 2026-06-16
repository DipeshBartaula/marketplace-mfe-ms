from pathlib import Path

from pydantic_settings import BaseSettings, SettingsConfigDict


DEFAULT_DATABASE_PATH = Path(__file__).resolve().parents[2] / "data" / "listings.db"


class Settings(BaseSettings):
    PORT: int = 8000
    DATABASE_URL: str = f"sqlite:///{DEFAULT_DATABASE_PATH.as_posix()}"

    INTERNAL_JWT_ISSUER: str = "bff"
    INTERNAL_JWT_AUDIENCE: str = "listing-service"
    INTERNAL_JWT_SECRET: str = "super-secret-default-key-for-local-dev-only"

    model_config = SettingsConfigDict(env_file=".env", env_file_encoding="utf-8")

settings = Settings()
