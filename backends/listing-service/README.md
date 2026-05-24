# Listing Service

This is the backend service for the Listings Microfrontend (`listings-mfe`), built with **FastAPI** and **SQLAlchemy**.

## 🚀 Getting Started

Follow these instructions to set up and run the project locally.

### 1. Set Up Virtual Environment

It is highly recommended to run this service inside a Python virtual environment.
Navigate to this directory (`backends/listing-service`) and run:

```bash
# Create the virtual environment
python3 -m venv venv

# Activate it (macOS/Linux)
source venv/bin/activate
```

### 2. Install Dependencies

With your virtual environment active, install the required packages:

```bash
pip install -r requirements.txt
```

### 3. Seed the Database

We have provided a seed script to initialize the SQLite database (`listings.db`) with dummy sellers and listings. To run it:

```bash
python seed.py
```
*(You can run this anytime to reset the database to its default state).*

### 4. Run the Development Server

Start the FastAPI application using `uvicorn`:

```bash
uvicorn app.main:app --reload
```

The API will be available at `http://127.0.0.1:8000`.
You can view the interactive API documentation (Swagger UI) by visiting `http://127.0.0.1:8000/docs`.

---

## 📁 Folder Structure Explained

This project follows a clean, layered architecture to keep database logic, business logic, and API routes separate.

* **`app/main.py`**: The entry point of the application where the FastAPI instance is created and routers are included.
* **`app/core/`**: Contains core configurations.
  * `database.py`: Sets up the SQLAlchemy database engine and session.
* **`app/models/`**: (The Database Layer)
  * Contains SQLAlchemy models. These define the actual structure of the database tables (how data is physically stored).
* **`app/schemas/`**: (The API/Validation Layer)
  * Contains Pydantic models. These define the shape of the data moving in and out of the API. They handle data validation and serialization (e.g., ensuring a `POST` request has all required fields).
* **`app/repositories/`**: (The Data Access Layer)
  * Contains all direct database queries (CRUD operations). This keeps SQL/ORM logic out of the controllers and services.
* **`app/services/`**: (The Business Logic Layer)
  * Contains business rules. It acts as the middleman between controllers and repositories. If an entity needs complex validation or processing before saving, it happens here.
* **`app/controllers/`**: (The Routing Layer)
  * Contains the actual FastAPI API routes (endpoints). They receive the HTTP request, call the appropriate `service`, and return the response. No business or database logic should live here!
