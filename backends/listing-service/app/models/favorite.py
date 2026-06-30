from sqlalchemy import Column, String, ForeignKey
from sqlalchemy.orm import relationship
from app.core.database import Base

class Favorite(Base):
    __tablename__ = "favorites"

    user_id = Column(String, primary_key=True, index=True)
    listing_id = Column(String, ForeignKey("listings.id", ondelete="CASCADE"), primary_key=True, index=True)

    listing = relationship("Listing")
