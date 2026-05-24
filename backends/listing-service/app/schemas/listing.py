from pydantic import BaseModel, Field
from datetime import datetime
from typing import Optional, List

class SellerBase(BaseModel):
    name: str
    avatar: str
    rating: float
    reviewsCount: int

class SellerCreate(SellerBase):
    pass

class Seller(SellerBase):
    id: str

    class Config:
        from_attributes = True

class ListingBase(BaseModel):
    title: str
    category: str
    price: float
    condition: str
    description: str
    location: str
    material: str
    images: List[str] = []
    
    badge: Optional[str] = None
    badgePosition: Optional[str] = None

class ListingCreate(ListingBase):
    seller_id: str

class ListingUpdate(BaseModel):
    title: Optional[str] = None
    category: Optional[str] = None
    price: Optional[float] = None
    condition: Optional[str] = None
    description: Optional[str] = None
    location: Optional[str] = None
    material: Optional[str] = None
    images: Optional[List[str]] = None
    badge: Optional[str] = None
    badgePosition: Optional[str] = None

class Listing(ListingBase):
    id: str
    listedDate: datetime
    seller: Seller

    class Config:
        from_attributes = True

class ListingPreview(BaseModel):
    id: str
    title: str
    category: str
    material: str
    price: float
    image: str
    badge: Optional[str] = None
    badgePosition: Optional[str] = None

