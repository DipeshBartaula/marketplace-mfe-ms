# Listing Service

This is the backend service for the Listings Microfrontend (`listings-mfe`), built with **FastAPI** and **SQLAlchemy**. 

It handles creating, reading, updating, and deleting product listings, categories, and materials. It also securely manages image uploads for listings.

---

## 🏗️ Architecture & Stack

- **Framework**: [FastAPI](https://fastapi.tiangolo.com/)
- **Database**: SQLite (via [SQLAlchemy](https://www.sqlalchemy.org/) ORM)
- **Configuration**: Pydantic Settings (`.env` file)
- **Authentication**: JWT-based (Tokens minted by the Go BFF Gateway)
- **Containerization**: Docker & Docker Compose

### Inter-Service Communication (BFF)
This service sits behind the **BFF Gateway (Backend-For-Frontend)**. The BFF handles OIDC logins with Zitadel and maintains the user session. 
When the BFF forwards a request to this service, it attaches an internal JWT signed with a shared secret (`INTERNAL_JWT_SECRET`). The Listing Service decodes this token to extract the user's ID (`seller`) to associate with the listing.

---

## 🚀 Getting Started (Local Development)

### 1. Environment Setup

Before running the application, you must configure the environment variables.

Copy the example environment file:
```bash
cp .env.example .env
```

Ensure the `INTERNAL_JWT_SECRET` in your `.env` perfectly matches the secret configured in the BFF Gateway, otherwise all protected requests will fail with `Signature verification failed`.

Additionally, to fetch seller details, this service needs a Personal Access Token (PAT) for Zitadel. Please refer to [ZITADEL-PAT.md](ZITADEL-PAT.md) for instructions on how to generate and configure `ZITADEL_MACHINE_TOKEN` and `ZITADEL_ISSUER_URL`.

### 2. Running with Docker Compose (Recommended)

To run the entire backend stack together (Listing Service, Profile Service, BFF, Redis):

```bash
cd ../ # Move up to the /backends directory
docker compose up --build
```
The Docker entrypoint automatically installs dependencies, seeds the SQLite database if it's empty, and starts the Uvicorn server on port `8000`.

### 3. Running Locally (Without Docker)

It is highly recommended to run this service inside a Python virtual environment.

```bash
# Create and activate virtual environment
python3 -m venv venv
source venv/bin/activate  # macOS/Linux

# Install dependencies
pip install -r requirements.txt

# Apply database migrations (creates `data/listings.db` and tables)
alembic upgrade head

# Seed the database with initial categories and dummy data
python seed.py

# Run the FastAPI development server
uvicorn app.main:app --reload --port 8000
```

The API will now be available at `http://localhost:8000`. 
Interactive API documentation (Swagger UI) is available at `http://localhost:8000/docs`.

---

## 🗄️ Database Migrations (Alembic)

We use **Alembic** to automate and manage database schema changes safely.

When the container starts via `docker compose up`, it automatically runs `alembic upgrade head` to ensure your local SQLite database schema matches the latest SQLAlchemy models before seeding.

### Making a Schema Change
If you modify an existing model or add a new model in `app/models/`, you **must** generate a migration script so everyone else's database can update safely without losing data.

1. Ensure your local virtual environment is active.
2. Run the autogenerate command with a descriptive message:
   ```bash
   alembic revision --autogenerate -m "added status column to listings"
   ```
3. A new python script will be created in `alembic/versions/`. Review this file to ensure it captured your changes correctly.
4. Commit this new migration file to Git! 

The next time anyone (or the pipeline) runs the app, the new migration will be automatically applied.

---

## 📁 Folder Structure Explained

This project follows a layered architecture to keep logic separated:

* **`app/main.py`**: The entry point of the application.
* **`app/core/`**: Core configurations (Database setup, Auth logic, Pydantic settings).
* **`app/models/`**: SQLAlchemy models. Defines the physical database tables.
* **`app/schemas/`**: Pydantic models. Defines request/response payloads and data validation.
* **`app/repositories/`**: Direct database queries (CRUD operations).
* **`app/services/`**: Business logic layer. Mediates between controllers and repositories.
* **`app/controllers/`**: FastAPI API routes. Defines endpoints and dependency injections.
* **`app/utils/`**: Helper utilities (e.g., file saving).
* **`data/`**: Local storage for the SQLite database file.
* **`uploads/`**: Local storage for uploaded images.
* **`seed.py`**: Script to pre-populate the database with categories, materials, and sample listings.
