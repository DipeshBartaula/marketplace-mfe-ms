from sqlalchemy import Column, Integer, String, Float, DateTime, ForeignKey, JSON
from sqlalchemy.sql import func
from sqlalchemy.orm import relationship
import uuid
from app.core.database import Base

def generate_uuid():
    return str(uuid.uuid4())

class Seller(Base):
    __tablename__ = "sellers"
    
    id = Column(String, primary_key=True, default=generate_uuid, index=True)
    name = Column(String, index=True)
    avatar = Column(String)
    rating = Column(Float)
    reviewsCount = Column(Integer)
    
    listings = relationship("Listing", back_populates="seller")

class Listing(Base):
    __tablename__ = "listings"

    id = Column(String, primary_key=True, default=generate_uuid, index=True)
    title = Column(String, index=True)
    category = Column(String, index=True)
    description = Column(String)
    price = Column(Float)
    condition = Column(String)
    location = Column(String)
    material = Column(String)
    listedDate = Column(DateTime(timezone=True), server_default=func.now())
    images = Column(JSON, default=list) # JSON array of strings
    
    # Badge related fields (for preview)
    badge = Column(String, nullable=True)
    badgePosition = Column(String, nullable=True)
    
    # Relationship to seller
    seller_id = Column(String, ForeignKey("sellers.id"))
    seller = relationship("Seller", back_populates="listings")
