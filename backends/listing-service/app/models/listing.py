from sqlalchemy import Column, Integer, String, Float, DateTime, ForeignKey, Enum
import enum
from sqlalchemy.sql import func
from sqlalchemy.orm import relationship
import uuid
from app.core.database import Base

from app.utils.id_utils import generate_uuid

class ConditionEnum(str, enum.Enum):
    NEW = "New"
    EXCELLENT = "Excellent"
    GOOD = "Good"
    FAIR = "Fair"


class Listing(Base):
    __tablename__ = "listings"

    id = Column(String, primary_key=True, default=generate_uuid, index=True)
    title = Column(String, index=True)
    category_id = Column(Integer, ForeignKey("categories.id"))
    category = relationship("Category", back_populates="listings")
    description = Column(String)
    price = Column(Float)
    condition = Column(Enum(ConditionEnum))
    location = Column(String)
    material_id = Column(Integer, ForeignKey("materials.id"))
    material = relationship("Material", back_populates="listings")
    listedDate = Column(DateTime(timezone=True), server_default=func.now())
    images = relationship("Image", back_populates="listing")
    colour = Column(String, nullable=True)
    deleted_at = Column(DateTime(timezone=True), nullable=True, index=True)
    updated_at = Column(DateTime(timezone=True), onupdate=func.now(), nullable=True)
    
    # Badge related fields (for preview)
    badge = Column(String, nullable=True)
    badgePosition = Column(String, nullable=True)
    
    # Zitadel Reference
    seller = Column(String, index=True)
