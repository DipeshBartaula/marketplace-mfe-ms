from pathlib import Path

from sqlalchemy import create_engine
from sqlalchemy.engine import make_url
from sqlalchemy.orm import declarative_base
from sqlalchemy.orm import sessionmaker

from app.core.config import settings


def _resolve_database_url(database_url: str) -> str:
    url = make_url(database_url)

    if url.get_backend_name() != "sqlite" or not url.database or url.database == ":memory:":
        return database_url

    db_path = Path(url.database)
    if not db_path.is_absolute():
        db_path = Path(__file__).resolve().parents[2] / db_path

    db_path.parent.mkdir(parents=True, exist_ok=True)
    return f"sqlite:///{db_path.as_posix()}"


SQLALCHEMY_DATABASE_URL = _resolve_database_url(settings.DATABASE_URL)

engine = create_engine(
    SQLALCHEMY_DATABASE_URL, connect_args={"check_same_thread": False}
)
SessionLocal = sessionmaker(autocommit=False, autoflush=False, bind=engine)

Base = declarative_base()

def get_db():
    db = SessionLocal()
    try:
        yield db
    finally:
        db.close()
