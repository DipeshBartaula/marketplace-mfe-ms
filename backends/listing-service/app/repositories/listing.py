from sqlalchemy.orm import Session
from app.models.listing import Listing
from app.schemas.listing import ListingCreate, ListingUpdate

class ListingRepository:
    def get_listing(self, db: Session, listing_id: str):
        return db.query(Listing).filter(Listing.id == listing_id).first()

    def get_listings(self, db: Session, skip: int = 0, limit: int = 100):
        return db.query(Listing).offset(skip).limit(limit).all()

    def create_listing(self, db: Session, listing: ListingCreate):
        db_listing = Listing(**listing.model_dump())
        db.add(db_listing)
        db.commit()
        db.refresh(db_listing)
        return db_listing

    def update_listing(self, db: Session, listing_id: str, listing: ListingUpdate):
        db_listing = self.get_listing(db, listing_id)
        if db_listing:
            update_data = listing.model_dump(exclude_unset=True)
            for key, value in update_data.items():
                setattr(db_listing, key, value)
            db.commit()
            db.refresh(db_listing)
        return db_listing

    def delete_listing(self, db: Session, listing_id: str):
        db_listing = self.get_listing(db, listing_id)
        if db_listing:
            db.delete(db_listing)
            db.commit()
        return db_listing

