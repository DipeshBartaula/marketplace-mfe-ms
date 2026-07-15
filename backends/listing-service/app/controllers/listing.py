from typing import List
from fastapi import APIRouter, Depends, HTTPException, status, File, UploadFile, Form
import json
from sqlalchemy.orm import Session

from app.schemas.listing import Listing, ListingCreate, ListingUpdate, Category, Material
from app.core.database import get_db
from app.services.listing import ListingService
from app.core.auth import get_current_user_id

router = APIRouter(
    prefix="/listings",
    tags=["listings"],
)

listing_service = ListingService()

@router.post("/", response_model=Listing, status_code=status.HTTP_201_CREATED)
def create_listing(
    listing_data: str = Form(...),
    images: List[UploadFile] = File(default=[]),
    db: Session = Depends(get_db),
    user_id: str = Depends(get_current_user_id)
):
    try:
        listing_dict = json.loads(listing_data)
        # Assign the seller from the authenticated token before validation
        listing_dict["seller"] = user_id
        listing = ListingCreate(**listing_dict)
    except Exception as e:
        raise HTTPException(status_code=400, detail=f"Invalid listing data: {str(e)}")
        
    return listing_service.create_listing_with_files(db=db, listing=listing, files=images)

@router.get("/", response_model=List[Listing])
def read_listings(skip: int = 0, limit: int = 100, db: Session = Depends(get_db)):
    return listing_service.get_listings(db, skip=skip, limit=limit)

@router.get("/categories", response_model=List[Category])
def read_categories(db: Session = Depends(get_db)):
    return listing_service.get_categories(db)

@router.get("/materials", response_model=List[Material])
def read_materials(db: Session = Depends(get_db)):
    return listing_service.get_materials(db)

@router.get("/me", response_model=List[Listing])
def read_my_listings(skip: int = 0, limit: int = 100, db: Session = Depends(get_db), user_id: str = Depends(get_current_user_id)):
    return listing_service.get_listings_by_seller(db, seller_id=user_id, skip=skip, limit=limit)

@router.get("/seller/{seller_id}", response_model=List[Listing])
def read_seller_listings(seller_id: str, skip: int = 0, limit: int = 10, db: Session = Depends(get_db)):
    return listing_service.get_listings_by_seller(db, seller_id=seller_id, skip=skip, limit=limit)

@router.get("/{listing_id}", response_model=Listing)
def read_listing(listing_id: str, db: Session = Depends(get_db)):
    db_listing = listing_service.get_listing(db, listing_id=listing_id)
    if db_listing is None:
        raise HTTPException(status_code=404, detail="Listing not found")
    return db_listing

@router.put("/{listing_id}", response_model=Listing)
def update_listing(
    listing_id: str, 
    listing_data: str = Form(...),
    images: List[UploadFile] = File(default=[]),
    db: Session = Depends(get_db),
    user_id: str = Depends(get_current_user_id)
):
    # Verify the listing exists and the user is the seller
    db_listing = listing_service.get_listing(db, listing_id=listing_id)
    if db_listing is None:
        raise HTTPException(status_code=404, detail="Listing not found")
    if db_listing.seller != user_id:
        raise HTTPException(status_code=403, detail="Not authorized to update this listing")

    try:
        listing_dict = json.loads(listing_data)
        listing = ListingUpdate(**listing_dict)
    except Exception as e:
        raise HTTPException(status_code=400, detail=f"Invalid listing data: {str(e)}")
        
    updated_listing = listing_service.update_listing_with_files(db, listing_id=listing_id, listing=listing, files=images)
    return updated_listing

@router.delete("/{listing_id}", response_model=Listing)
def delete_listing(
    listing_id: str, 
    db: Session = Depends(get_db),
    user_id: str = Depends(get_current_user_id)
):
    # Verify the listing exists and the user is the seller
    db_listing = listing_service.get_listing(db, listing_id=listing_id)
    if db_listing is None:
        raise HTTPException(status_code=404, detail="Listing not found")
    if db_listing.seller != user_id:
        raise HTTPException(status_code=403, detail="Not authorized to delete this listing")

    deleted_listing = listing_service.delete_listing(db, listing_id=listing_id)
    return deleted_listing

