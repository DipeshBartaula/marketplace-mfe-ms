from sqlalchemy.orm import Session, joinedload
from datetime import datetime, timezone
from app.models.listing import Listing
from app.models.image import Image
from app.schemas.listing import ListingCreate, ListingUpdate

class ListingRepository:
    def get_listing(self, db: Session, listing_id: str):
        return db.query(Listing).options(joinedload(Listing.category), joinedload(Listing.material), joinedload(Listing.images)).filter(Listing.id == listing_id, Listing.deleted_at == None).first()

    def get_listings(self, db: Session, skip: int = 0, limit: int = 100):
        return db.query(Listing).options(joinedload(Listing.category), joinedload(Listing.material), joinedload(Listing.images)).filter(Listing.deleted_at == None).offset(skip).limit(limit).all()

    def create_listing(self, db: Session, listing: ListingCreate):
        dump = listing.model_dump()
        image_urls = dump.pop("image_urls", [])
        db_listing = Listing(**dump)
        db.add(db_listing)
        db.flush()
        
        for url in image_urls:
            db.add(Image(url=url, listing_id=db_listing.id))
            
        db.commit()
        db.refresh(db_listing)
        return db_listing

    def update_listing(self, db: Session, listing_id: str, listing: ListingUpdate):
        db_listing = self.get_listing(db, listing_id)
        if db_listing:
            update_data = listing.model_dump(exclude_unset=True)
            image_urls = update_data.pop("image_urls", None)
            
            for key, value in update_data.items():
                setattr(db_listing, key, value)
                
            if image_urls is not None:
                db.query(Image).filter(Image.listing_id == listing_id).delete()
                for url in image_urls:
                    db.add(Image(url=url, listing_id=listing_id))
                    
            db.commit()
            db.refresh(db_listing)
        return db_listing

    def delete_listing(self, db: Session, listing_id: str):
        db_listing = self.get_listing(db, listing_id)
        if db_listing:
            db_listing.deleted_at = datetime.now(timezone.utc)
            db.commit()
            db.refresh(db_listing)
        return db_listing

