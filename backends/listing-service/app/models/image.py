from sqlalchemy import Column, Integer, String, ForeignKey
from sqlalchemy.orm import relationship
from app.core.database import Base

class Image(Base):
    __tablename__ = "images"

    id = Column(Integer, primary_key=True, autoincrement=True, index=True)
    url = Column(String, nullable=False)
    listing_id = Column(String, ForeignKey("listings.id"), index=True)

    listing = relationship("Listing", back_populates="images")
