from sqlalchemy.orm import Session
from app.repositories.listing import ListingRepository
from app.schemas.listing import ListingCreate, ListingUpdate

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

