import datetime
from sqlalchemy.orm import Session
from app.core.database import SessionLocal, Base, engine
from app.models.listing import Seller, Listing
import uuid

def generate_id():
    return str(uuid.uuid4())

def seed_data():
    print("Creating tables...")
    Base.metadata.create_all(bind=engine)
    
    db: Session = SessionLocal()
    
    # Check if data already exists
    if db.query(Seller).first():
        print("Database already seeded. Skipping.")
        db.close()
        return

    print("Seeding sellers...")
    seller1_id = "s1"
    seller2_id = "s2"
    
    seller1 = Seller(
        id=seller1_id,
        name="Vintage Watches Inc.",
        avatar="https://ui-avatars.com/api/?name=Vintage+Watches&background=0D8ABC&color=fff",
        rating=4.8,
        reviewsCount=124
    )
    
    seller2 = Seller(
        id=seller2_id,
        name="Luxe Jewelers",
        avatar="https://ui-avatars.com/api/?name=Luxe+Jewelers&background=D81B60&color=fff",
        rating=4.9,
        reviewsCount=89
    )
    
    db.add_all([seller1, seller2])
    db.commit()

    print("Seeding listings...")
    
    watch_image = "https://lh3.googleusercontent.com/aida-public/AB6AXuCVDfPZTy6TdocWAr9Po00xFEMaOeS_quxF9FdZ8_xWZN9IylywptdybpqOMHSHsOtbhGk99aI-cAG4Nc_VfE4GAiwx9pOyCNko7kA8s1pWI4KLL1XV-dfnvM1xXlNYSS2c_0Mdbl6M2NJzzx2_V5Uk2JAzm_ug2Z_chE8fvQWSrOlUXtYkcKbFRdAEt10CDY1fkpazUHZ3SXEfsBaygVFfaYrTUHHH8aS2NwSuOe9JZZoEf1werRy5SrpHdNzC2T6nws1l2zL2pUB5"
    jewelry_image = "https://lh3.googleusercontent.com/aida-public/AB6AXuBlg98MskyP1SnA6cT341l3WzNDruqFaWLTxedkzY5fd717OVuqBrXp5vex-hqBWptanonME7rBrBLBoiEhiFxDxJzhabPufBjUhzr9xVZYoaoebJC2CD07PZu7I88TVcpine7Qe1sy0NaIpNDviEQsWAeowgGmd8iCvz1R46pSAbP87ajPf5H4vDjrA4QFxMmraUhG_TptD-VpEM2PocwgxEruuRYzzniktiL6TT5UIG_hfe3Bju08nACuqHaIsVrqkGVlWWDmpi6K"
    leather_image = "https://lh3.googleusercontent.com/aida-public/AB6AXuCURDdKLF97JdsMN5LbkkFoScLs9Zl_0CBJYHbNYzDV2sx26j5MgCNa1n-xHLI75VUFASr7BcwIpay1FUW0weHJFKOWK8z8gFp61m0iEajsq_NN9Z4aJbSbwWZ5GvabIy9CE88HVWWd1j6A7-8ctSaDzMU_CoC_-7-z_aVhxfSbk9E4nfKoC3UsYxZAx_QbGz4M6QxhV--gHzII0XBK1lFdR0YaBgCzzOgclVH1tUUWLOZw-FqGDh-2mwZzAMW3tANrRhwJZlPSgjG9"

    listings = [
        Listing(
            id="1",
            title="Aethelgard Chrono",
            category="WATCHES",
            description="A magnificent vintage chronograph.",
            price=4200.0,
            condition="Excellent",
            location="Zurich, Switzerland",
            material="STEEL / LIMITED",
            listedDate=datetime.datetime.now(datetime.timezone.utc),
            images=[watch_image],
            badge="Certified",
            badgePosition="top-left",
            seller_id=seller1_id
        ),
        Listing(
            id="2",
            title="Void Singlet",
            category="JEWELRY",
            description="Elegant minimalist necklace.",
            price=1850.0,
            condition="New",
            location="Paris, France",
            material="18K RECYCLED GOLD",
            listedDate=datetime.datetime.now(datetime.timezone.utc),
            images=[jewelry_image],
            badge="Seller: @VOIDX",
            badgePosition="top-right",
            seller_id=seller2_id
        ),
        Listing(
            id="3",
            title="Monolith Brief",
            category="LEATHER",
            description="Premium calfskin leather briefcase.",
            price=950.0,
            condition="Good",
            location="Milan, Italy",
            material="FULL-GRAIN CALFSKIN",
            listedDate=datetime.datetime.now(datetime.timezone.utc),
            images=[leather_image],
            badge=None,
            badgePosition=None,
            seller_id=seller1_id
        ),
        Listing(
            id="4",
            title="Archive Ref. 9",
            category="WATCHES",
            description="Classic vintage watch from 1972.",
            price=2100.0,
            condition="Good",
            location="London, UK",
            material="CIRCA 1972",
            listedDate=datetime.datetime.now(datetime.timezone.utc),
            images=[watch_image],
            badge="Archive",
            badgePosition="bottom-left",
            seller_id=seller1_id
        ),
        Listing(
            id="5",
            title="Eclipse Ring",
            category="JEWELRY",
            description="Beautiful platinum diamond ring.",
            price=12500.0,
            condition="Excellent",
            location="New York, USA",
            material="PLATINUM / DIAMOND",
            listedDate=datetime.datetime.now(datetime.timezone.utc),
            images=[jewelry_image],
            badge="Museum Quality",
            badgePosition="top-right",
            seller_id=seller2_id
        )
    ]
    
    db.add_all(listings)
    db.commit()
    
    print(f"Successfully seeded {len(listings)} listings and 2 sellers.")
    db.close()

if __name__ == "__main__":
    seed_data()
