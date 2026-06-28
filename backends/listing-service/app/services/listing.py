from sqlalchemy.orm import Session
from app.repositories.listing import ListingRepository
from app.schemas.listing import ListingCreate, ListingUpdate
import os
import uuid
import shutil
from typing import List
from fastapi import UploadFile

from app.utils.file_utils import save_upload_files
from app.clients.zitadel import ZitadelClient

class ListingService:
    def __init__(self):
        self.repository = ListingRepository()
        self.zitadel_client = ZitadelClient()

    def get_listing(self, db: Session, listing_id: str):
        db_listing = self.repository.get_listing(db, listing_id)
        if db_listing and db_listing.seller:
            seller_details = self.zitadel_client.get_user_by_id(db_listing.seller)
            if seller_details:
                # Attach to the SQLAlchemy model instance directly 
                # (since Config.from_attributes=True is used in Pydantic, it will read it)
                setattr(db_listing, 'seller_details', seller_details)
        return db_listing

    def get_listings(self, db: Session, skip: int = 0, limit: int = 100):
        return self.repository.get_listings(db, skip, limit)

    def get_listings_by_seller(self, db: Session, seller_id: str, skip: int = 0, limit: int = 100):
        return self.repository.get_listings_by_seller(db, seller_id, skip, limit)

    def get_categories(self, db: Session):
        return self.repository.get_categories(db)

    def get_materials(self, db: Session):
        return self.repository.get_materials(db)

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
        db_listing = self.repository.get_listing(db, listing_id)
        if not db_listing:
            return None
            
        if files and any(f.filename for f in files):
            from app.utils.constants import get_static_image_url
            
            new_files = []
            existing_urls_from_files = []
            existing_db_filenames = {img.url.split('/')[-1] for img in db_listing.images}
            
            for file in files:
                if file.filename and file.filename in existing_db_filenames:
                    existing_urls_from_files.append(get_static_image_url(file.filename))
                elif file.filename:
                    new_files.append(file)
            
            new_image_urls = save_upload_files(new_files) if new_files else []
            all_added_urls = existing_urls_from_files + new_image_urls
            
            # If client didn't explicitly send image_urls, preserve existing ones
            if listing.image_urls is None:
                # But if they sent files that map to existing images, maybe they are using files for everything
                if existing_urls_from_files:
                    listing.image_urls = all_added_urls
                else:
                    listing.image_urls = [img.url for img in db_listing.images] + all_added_urls
            else:
                listing.image_urls.extend(all_added_urls)
            
        return self.repository.update_listing(db, listing_id, listing)

