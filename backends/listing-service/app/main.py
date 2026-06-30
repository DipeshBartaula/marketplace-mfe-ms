from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from fastapi.staticfiles import StaticFiles

from app.core.database import engine
from app.models import Base
from app.controllers import listing, favorite
from app.utils.constants import STATIC_MOUNT_PATH, STATIC_DIR


app = FastAPI(title="Listing Service API")

# Configure CORS for microfrontend access
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"], 
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

app.include_router(listing.router)
app.include_router(favorite.router)

import os
os.makedirs(STATIC_DIR, exist_ok=True)
# Mount static files for images
app.mount(STATIC_MOUNT_PATH, StaticFiles(directory=STATIC_DIR), name="static")

@app.get("/")
def read_root():
    return {"message": "Welcome to the Listing Service API"}
