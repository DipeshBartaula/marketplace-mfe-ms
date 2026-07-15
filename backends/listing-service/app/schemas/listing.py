from pydantic import BaseModel, Field
from datetime import datetime
from typing import Optional, List
from app.models.listing import ConditionEnum

class SellerDetails(BaseModel):
    id: str
    email: Optional[str] = None
    first_name: Optional[str] = None
    last_name: Optional[str] = None
    phone: Optional[str] = None
    avatar_url: Optional[str] = None

class Category(BaseModel):
    id: int
    name: str

    class Config:
        from_attributes = True

class Material(BaseModel):
    id: int
    name: str

    class Config:
        from_attributes = True

class Image(BaseModel):
    id: int
    url: str

    class Config:
        from_attributes = True

class ListingBase(BaseModel):
    title: str
    category_id: int
    price: float
    condition: ConditionEnum
    description: str
    location: str
    material_id: int
    
    badge: Optional[str] = None
    badgePosition: Optional[str] = None
    colour: Optional[str] = None

class ListingCreate(ListingBase):
    seller: str
    image_urls: List[str] = []

class ListingUpdate(BaseModel):
    title: Optional[str] = None
    category_id: Optional[int] = None
    price: Optional[float] = None
    condition: Optional[ConditionEnum] = None
    description: Optional[str] = None
    location: Optional[str] = None
    material_id: Optional[int] = None
    image_urls: Optional[List[str]] = None
    badge: Optional[str] = None
    badgePosition: Optional[str] = None
    colour: Optional[str] = None

class Listing(ListingBase):
    category: Category
    material: Material
    images: List[Image]
    id: str
    listedDate: datetime
    seller: str
    seller_details: Optional[SellerDetails] = None
    deleted_at: Optional[datetime] = None
    updated_at: Optional[datetime] = None

    class Config:
        from_attributes = True

class ListingPreview(BaseModel):
    id: str
    title: str
    category: Category
    material: Material
    price: float
    image: str
    badge: Optional[str] = None
    badgePosition: Optional[str] = None
    colour: Optional[str] = None

