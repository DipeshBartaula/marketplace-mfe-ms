from sqlalchemy.orm import Session, joinedload
from app.models.favorite import Favorite
from app.models.listing import Listing

class FavoriteRepository:
    def get_favorites(self, db: Session, user_id: str):
        favorites = (
            db.query(Favorite)
            .join(Listing)
            .options(
                joinedload(Favorite.listing).joinedload(Listing.category),
                joinedload(Favorite.listing).joinedload(Listing.material),
                joinedload(Favorite.listing).joinedload(Listing.images),
            )
            .filter(Favorite.user_id == user_id)
            .filter(Listing.deleted_at.is_(None))
            .all()
        )
        return [fav.listing for fav in favorites]

    def add_favorite(self, db: Session, user_id: str, listing_id: str):
        # Verify the listing exists and is not soft-deleted
        listing = db.query(Listing).filter(Listing.id == listing_id, Listing.deleted_at.is_(None)).first()
        if not listing:
            return None

        # Check if already favorited
        db_favorite = db.query(Favorite).filter(Favorite.user_id == user_id, Favorite.listing_id == listing_id).first()
        if not db_favorite:
            db_favorite = Favorite(user_id=user_id, listing_id=listing_id)
            db.add(db_favorite)
            db.commit()
        
        # Load relationships fully before returning
        return db.query(Listing).options(
            joinedload(Listing.category),
            joinedload(Listing.material),
            joinedload(Listing.images)
        ).filter(Listing.id == listing_id).first()

    def delete_favorite(self, db: Session, user_id: str, listing_id: str):
        db_favorite = db.query(Favorite).filter(Favorite.user_id == user_id, Favorite.listing_id == listing_id).first()
        if db_favorite:
            # Load listing to return it
            listing = db.query(Listing).options(
                joinedload(Listing.category),
                joinedload(Listing.material),
                joinedload(Listing.images)
            ).filter(Listing.id == listing_id).first()
            
            db.delete(db_favorite)
            db.commit()
            return listing
        return None
