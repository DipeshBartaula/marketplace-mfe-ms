from typing import List
from fastapi import APIRouter, Depends, HTTPException, status
from sqlalchemy.orm import Session

from app.schemas.listing import Listing
from app.core.database import get_db
from app.services.favorite import FavoriteService
from app.core.auth import get_current_user_id

router = APIRouter(
    prefix="/favorites",
    tags=["favorites"],
)

favorite_service = FavoriteService()

@router.post("/{listing_id}", response_model=Listing, status_code=status.HTTP_201_CREATED)
def add_favorite(
    listing_id: str,
    db: Session = Depends(get_db),
    user_id: str = Depends(get_current_user_id)
):
    listing = favorite_service.add_favorite(db=db, user_id=user_id, listing_id=listing_id)
    if listing is None:
        raise HTTPException(status_code=404, detail="Listing not found or cannot be favorited")
    return listing

@router.get("/", response_model=List[Listing])
def read_favorites(
    db: Session = Depends(get_db),
    user_id: str = Depends(get_current_user_id)
):
    return favorite_service.get_favorites(db=db, user_id=user_id)

@router.delete("/{listing_id}", response_model=Listing)
def delete_favorite(
    listing_id: str,
    db: Session = Depends(get_db),
    user_id: str = Depends(get_current_user_id)
):
    listing = favorite_service.delete_favorite(db=db, user_id=user_id, listing_id=listing_id)
    if listing is None:
        raise HTTPException(status_code=404, detail="Favorite association not found")
    return listing
