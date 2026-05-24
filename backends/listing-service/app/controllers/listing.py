from typing import List
from fastapi import APIRouter, Depends, HTTPException, status
from sqlalchemy.orm import Session

from app.schemas.listing import Listing, ListingCreate, ListingUpdate
from app.core.database import get_db
from app.services.listing import ListingService

router = APIRouter(
    prefix="/listings",
    tags=["listings"],
)

listing_service = ListingService()

@router.post("/", response_model=Listing, status_code=status.HTTP_201_CREATED)
def create_listing(listing: ListingCreate, db: Session = Depends(get_db)):
    return listing_service.create_listing(db=db, listing=listing)

@router.get("/", response_model=List[Listing])
def read_listings(skip: int = 0, limit: int = 100, db: Session = Depends(get_db)):
    return listing_service.get_listings(db, skip=skip, limit=limit)

@router.get("/{listing_id}", response_model=Listing)
def read_listing(listing_id: str, db: Session = Depends(get_db)):
    db_listing = listing_service.get_listing(db, listing_id=listing_id)
    if db_listing is None:
        raise HTTPException(status_code=404, detail="Listing not found")
    return db_listing

@router.put("/{listing_id}", response_model=Listing)
def update_listing(listing_id: str, listing: ListingUpdate, db: Session = Depends(get_db)):
    db_listing = listing_service.update_listing(db, listing_id=listing_id, listing=listing)
    if db_listing is None:
        raise HTTPException(status_code=404, detail="Listing not found")
    return db_listing

@router.delete("/{listing_id}", response_model=Listing)
def delete_listing(listing_id: str, db: Session = Depends(get_db)):
    db_listing = listing_service.delete_listing(db, listing_id=listing_id)
    if db_listing is None:
        raise HTTPException(status_code=404, detail="Listing not found")
    return db_listing

