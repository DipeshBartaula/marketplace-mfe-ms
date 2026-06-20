from sqlalchemy.orm import Session
from app.repositories.favorite import FavoriteRepository

class FavoriteService:
    def __init__(self):
        self.repository = FavoriteRepository()

    def get_favorites(self, db: Session, user_id: str):
        return self.repository.get_favorites(db, user_id)

    def add_favorite(self, db: Session, user_id: str, listing_id: str):
        return self.repository.add_favorite(db, user_id, listing_id)

    def delete_favorite(self, db: Session, user_id: str, listing_id: str):
        return self.repository.delete_favorite(db, user_id, listing_id)
