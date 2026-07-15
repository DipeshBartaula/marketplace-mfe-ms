from sqlalchemy.orm import Session, joinedload
from datetime import datetime, timezone
from app.models.listing import Listing
from app.models.image import Image
from app.models.category import Category
from app.models.material import Material
from app.schemas.listing import ListingCreate, ListingUpdate

class ListingRepository:
    def get_listing(self, db: Session, listing_id: str):
        return db.query(Listing).options(joinedload(Listing.category), joinedload(Listing.material), joinedload(Listing.images)).filter(Listing.id == listing_id).first()

    def get_listings(self, db: Session, skip: int = 0, limit: int = 100):
        return (
            db.query(Listing)
            .options(joinedload(Listing.category), joinedload(Listing.material), joinedload(Listing.images))
            .filter(Listing.deleted_at.is_(None))
            .order_by(Listing.listedDate.desc())
            .offset(skip)
            .limit(limit)
            .all()
        )

    def get_listings_by_seller(self, db: Session, seller_id: str, skip: int = 0, limit: int = 100):
        return db.query(Listing).options(joinedload(Listing.category), joinedload(Listing.material), joinedload(Listing.images)).filter(Listing.seller == seller_id).order_by(Listing.listedDate.desc()).offset(skip).limit(limit).all()

    def get_categories(self, db: Session):
        return db.query(Category).all()

    def get_materials(self, db: Session):
        return db.query(Material).all()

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
                # Normalize incoming urls: if they are just filenames, prepend the static path
                from app.utils.constants import STATIC_IMAGES_PATH
                normalized_image_urls = []
                for url in image_urls:
                    if not url.startswith("http") and not url.startswith("/"):
                        normalized_image_urls.append(f"{STATIC_IMAGES_PATH}/{url}")
                    else:
                        normalized_image_urls.append(url)
                        
                existing_images = {img.url: img for img in db_listing.images}
                new_urls = set(normalized_image_urls)
                
                # Delete images that are no longer in the list
                for url, img in existing_images.items():
                    if url not in new_urls:
                        db.delete(img)
                        # Remove the physical file if possible
                        try:
                            import os
                            from app.utils.constants import UPLOAD_DIR
                            filename = url.split('/')[-1]
                            filepath = os.path.join(UPLOAD_DIR, filename)
                            if os.path.exists(filepath):
                                os.remove(filepath)
                        except Exception:
                            pass
                
                # Add new images
                for url in normalized_image_urls:
                    if url not in existing_images:
                        db.add(Image(url=url, listing_id=listing_id))

                    
            # Manually manage updated_at
            db_listing.updated_at = datetime.now(timezone.utc)
            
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
