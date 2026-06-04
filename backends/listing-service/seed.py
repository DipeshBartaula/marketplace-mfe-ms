import datetime
from sqlalchemy.orm import Session
from app.core.database import SessionLocal, Base, engine
from app.models.listing import Listing, ConditionEnum
from app.models.category import Category
from app.models.material import Material
from app.models.image import Image
from app.utils.file_utils import download_image_locally
from app.utils.id_utils import generate_uuid as generate_id

def seed_data():
    print("Creating tables...")
    Base.metadata.create_all(bind=engine)
    
    db: Session = SessionLocal()
    
    # Check if data already exists
    if db.query(Listing).first():
        print("Database already seeded. Skipping.")
        db.close()
        return

    print("Seeding listings...")
    
    seller1_zitadel_id = "123456789012345678"
    seller2_zitadel_id = "987654321098765432"

    watch_image_url = "https://lh3.googleusercontent.com/aida-public/AB6AXuCVDfPZTy6TdocWAr9Po00xFEMaOeS_quxF9FdZ8_xWZN9IylywptdybpqOMHSHsOtbhGk99aI-cAG4Nc_VfE4GAiwx9pOyCNko7kA8s1pWI4KLL1XV-dfnvM1xXlNYSS2c_0Mdbl6M2NJzzx2_V5Uk2JAzm_ug2Z_chE8fvQWSrOlUXtYkcKbFRdAEt10CDY1fkpazUHZ3SXEfsBaygVFfaYrTUHHH8aS2NwSuOe9JZZoEf1werRy5SrpHdNzC2T6nws1l2zL2pUB5"
    jewelry_image_url = "https://lh3.googleusercontent.com/aida-public/AB6AXuBlg98MskyP1SnA6cT341l3WzNDruqFaWLTxedkzY5fd717OVuqBrXp5vex-hqBWptanonME7rBrBLBoiEhiFxDxJzhabPufBjUhzr9xVZYoaoebJC2CD07PZu7I88TVcpine7Qe1sy0NaIpNDviEQsWAeowgGmd8iCvz1R46pSAbP87ajPf5H4vDjrA4QFxMmraUhG_TptD-VpEM2PocwgxEruuRYzzniktiL6TT5UIG_hfe3Bju08nACuqHaIsVrqkGVlWWDmpi6K"
    leather_image_url = "https://lh3.googleusercontent.com/aida-public/AB6AXuCURDdKLF97JdsMN5LbkkFoScLs9Zl_0CBJYHbNYzDV2sx26j5MgCNa1n-xHLI75VUFASr7BcwIpay1FUW0weHJFKOWK8z8gFp61m0iEajsq_NN9Z4aJbSbwWZ5GvabIy9CE88HVWWd1j6A7-8ctSaDzMU_CoC_-7-z_aVhxfSbk9E4nfKoC3UsYxZAx_QbGz4M6QxhV--gHzII0XBK1lFdR0YaBgCzzOgclVH1tUUWLOZw-FqGDh-2mwZzAMW3tANrRhwJZlPSgjG9"

    watch_image = download_image_locally(watch_image_url, "seed_watch.jpg")
    jewelry_image = download_image_locally(jewelry_image_url, "seed_jewelry.jpg")
    leather_image = download_image_locally(leather_image_url, "seed_leather.jpg")

    print("Seeding categories...")
    watches_category = Category(id=1, name="WATCHES")
    jewelry_category = Category(id=2, name="JEWELRY")
    leather_category = Category(id=3, name="LEATHER")
    
    print("Seeding materials...")
    steel_material = Material(id=1, name="STEEL / LIMITED")
    gold_material = Material(id=2, name="18K RECYCLED GOLD")
    calfskin_material = Material(id=3, name="FULL-GRAIN CALFSKIN")
    vintage_material = Material(id=4, name="CIRCA 1972")
    platinum_material = Material(id=5, name="PLATINUM / DIAMOND")
    
    db.add_all([
        watches_category, jewelry_category, leather_category,
        steel_material, gold_material, calfskin_material, vintage_material, platinum_material
    ])
    db.commit()

    listings = [
        Listing(
            id="1",
            title="Aethelgard Chrono",
            category_id=watches_category.id,
            description="A magnificent vintage chronograph.",
            price=4200.0,
            condition=ConditionEnum.EXCELLENT,
            location="Zurich, Switzerland",
            material_id=steel_material.id,
            listedDate=datetime.datetime.now(datetime.timezone.utc),
            images=[Image(url=watch_image), Image(url=watch_image + "?alt=1")],
            badge="Certified",
            badgePosition="top-left",
            seller=seller1_zitadel_id
        ),
        Listing(
            id="2",
            title="Void Singlet",
            category_id=jewelry_category.id,
            description="Elegant minimalist necklace.",
            price=1850.0,
            condition=ConditionEnum.NEW,
            location="Paris, France",
            material_id=gold_material.id,
            listedDate=datetime.datetime.now(datetime.timezone.utc),
            images=[Image(url=jewelry_image), Image(url=jewelry_image + "?alt=1")],
            badge="Seller: @VOIDX",
            badgePosition="top-right",
            seller=seller2_zitadel_id
        ),
        Listing(
            id="3",
            title="Monolith Brief",
            category_id=leather_category.id,
            description="Premium calfskin leather briefcase.",
            price=950.0,
            condition=ConditionEnum.GOOD,
            location="Milan, Italy",
            material_id=calfskin_material.id,
            listedDate=datetime.datetime.now(datetime.timezone.utc),
            images=[Image(url=leather_image), Image(url=leather_image + "?alt=1")],
            badge=None,
            badgePosition=None,
            seller=seller1_zitadel_id
        ),
        Listing(
            id="4",
            title="Archive Ref. 9",
            category_id=watches_category.id,
            description="Classic vintage watch from 1972.",
            price=2100.0,
            condition=ConditionEnum.GOOD,
            location="London, UK",
            material_id=vintage_material.id,
            listedDate=datetime.datetime.now(datetime.timezone.utc),
            images=[Image(url=watch_image), Image(url=watch_image + "?alt=2")],
            badge="Archive",
            badgePosition="bottom-left",
            seller=seller1_zitadel_id
        ),
        Listing(
            id="5",
            title="Eclipse Ring",
            category_id=jewelry_category.id,
            description="Beautiful platinum diamond ring.",
            price=12500.0,
            condition=ConditionEnum.EXCELLENT,
            location="New York, USA",
            material_id=platinum_material.id,
            listedDate=datetime.datetime.now(datetime.timezone.utc),
            images=[Image(url=jewelry_image), Image(url=jewelry_image + "?alt=2")],
            badge="Museum Quality",
            badgePosition="top-right",
            seller=seller2_zitadel_id
        )
    ]
    
    db.add_all(listings)
    db.commit()
    
    print(f"Successfully seeded {len(listings)} listings.")
    db.close()

if __name__ == "__main__":
    seed_data()
