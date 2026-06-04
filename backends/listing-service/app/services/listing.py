from sqlalchemy.orm import Session
from app.repositories.listing import ListingRepository
from app.schemas.listing import ListingCreate, ListingUpdate
import os
import uuid
import shutil
from typing import List
from fastapi import UploadFile

from app.utils.file_utils import save_upload_files

class ListingService:
    def __init__(self):
        self.repository = ListingRepository()

    def get_listing(self, db: Session, listing_id: str):
        return self.repository.get_listing(db, listing_id)

    def get_listings(self, db: Session, skip: int = 0, limit: int = 100):
        return self.repository.get_listings(db, skip, limit)

    def create_listing(self, db: Session, listing: ListingCreate):
        # Here we could add business logic, e.g., checking if price > 0
        return self.repository.create_listing(db, listing)

    def update_listing(self, db: Session, listing_id: str, listing: ListingUpdate):
        # Here we could check if listing exists before updating, or check user permissions
        return self.repository.update_listing(db, listing_id, listing)

    def delete_listing(self, db: Session, listing_id: str):
        return self.repository.delete_listing(db, listing_id)

    def create_listing_with_files(self, db: Session, listing: ListingCreate, files: List[UploadFile]):
        image_urls = save_upload_files(files)
        listing.image_urls.extend(image_urls)
        return self.repository.create_listing(db, listing)

    def update_listing_with_files(self, db: Session, listing_id: str, listing: ListingUpdate, files: List[UploadFile]):
        if files and any(f.filename for f in files):
            image_urls = save_upload_files(files)
            if listing.image_urls is None:
                listing.image_urls = []
            listing.image_urls.extend(image_urls)
        return self.repository.update_listing(db, listing_id, listing)

