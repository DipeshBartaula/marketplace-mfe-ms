import datetime
from sqlalchemy.orm import Session
from app.core.database import SessionLocal, Base, engine
from app.models.listing import Listing, ConditionEnum
from app.models.category import Category
from app.models.material import Material
from app.models.image import Image

def seed_data():
    print("Connecting to database...")
    
    db: Session = SessionLocal()
    
    # Check if data already exists
    if db.query(Listing).first():
        print("Database already seeded. Skipping.")
        db.close()
        return

    print("Seeding categories...")
    categories_data = [
        "Electronics",
        "Fashion & Accessories",
        "Home & Garden",
        "Sports & Outdoors",
        "Vehicles",
        "Collectibles & Art"
    ]
    categories = []
    for i, name in enumerate(categories_data, 1):
        cat = Category(id=i, name=name)
        categories.append(cat)
        
    print("Seeding materials...")
    materials_data = [
        "Metal",
        "Plastic / Synthetics",
        "Wood",
        "Fabric / Leather",
        "Glass / Ceramic",
        "Mixed Materials"
    ]
    materials = []
    for i, name in enumerate(materials_data, 1):
        mat = Material(id=i, name=name)
        materials.append(mat)
    
    db.add_all(categories)
    db.add_all(materials)
    db.commit()

    print("Seeding listings...")
    
    seller1_zitadel_id = "123456789012345678"
    seller2_zitadel_id = "987654321098765432"

    listings_data = [
        # Electronics
        {"title": "MacBook Pro M3", "cat": "Electronics", "mat": "Metal", "price": 1999.0, "cond": ConditionEnum.NEW, "loc": "San Jose", "desc": "Latest Apple MacBook Pro.", "img": "/static/images/seed_macbook.jpg", "badge": "New Arrival"},
        {"title": "Sony Alpha A7 IV", "cat": "Electronics", "mat": "Mixed Materials", "price": 2499.0, "cond": ConditionEnum.EXCELLENT, "loc": "Tokyo", "desc": "Mirrorless full-frame camera.", "img": "/static/images/seed_sony_camera.jpg", "badge": "Verified"},
        {"title": "AirPods Pro", "cat": "Electronics", "mat": "Plastic / Synthetics", "price": 199.0, "cond": ConditionEnum.NEW, "loc": "New York", "desc": "Noise-cancelling earbuds.", "img": "/static/images/seed_airpods.jpg", "badge": None},
        {"title": "Smart TV 4K", "cat": "Electronics", "mat": "Plastic / Synthetics", "price": 799.0, "cond": ConditionEnum.GOOD, "loc": "London", "desc": "55-inch smart television.", "img": "/static/images/seed_tv.jpg", "badge": "Sale"},
        
        # Fashion & Accessories
        {"title": "Rolex Submariner", "cat": "Fashion & Accessories", "mat": "Metal", "price": 11500.0, "cond": ConditionEnum.EXCELLENT, "loc": "Geneva", "desc": "Classic luxury dive watch.", "img": "/static/images/seed_rolex.jpg", "badge": "Authentic"},
        {"title": "Cashmere Sweater", "cat": "Fashion & Accessories", "mat": "Fabric / Leather", "price": 250.0, "cond": ConditionEnum.NEW, "loc": "Milan", "desc": "100% pure cashmere.", "img": "/static/images/seed_sweater.jpg", "badge": "Cozy"},
        {"title": "Designer Handbag", "cat": "Fashion & Accessories", "mat": "Fabric / Leather", "price": 1800.0, "cond": ConditionEnum.EXCELLENT, "loc": "Paris", "desc": "Premium leather tote.", "img": "/static/images/seed_handbag.jpg", "badge": "Vintage"},
        {"title": "Running Shoes", "cat": "Fashion & Accessories", "mat": "Mixed Materials", "price": 120.0, "cond": ConditionEnum.NEW, "loc": "Berlin", "desc": "Lightweight athletic footwear.", "img": "/static/images/seed_running_shoes.jpg", "badge": None},
        
        # Home & Garden
        {"title": "Oak Dining Table", "cat": "Home & Garden", "mat": "Wood", "price": 850.0, "cond": ConditionEnum.GOOD, "loc": "Portland", "desc": "Solid oak dining table for six.", "img": "/static/images/seed_dining_table.jpg", "badge": "Handmade"},
        {"title": "Leather Sofa", "cat": "Home & Garden", "mat": "Fabric / Leather", "price": 1200.0, "cond": ConditionEnum.GOOD, "loc": "Chicago", "desc": "Mid-century leather couch.", "img": "/static/images/seed_sofa.jpg", "badge": "Popular"},
        {"title": "Coffee Maker", "cat": "Home & Garden", "mat": "Mixed Materials", "price": 150.0, "cond": ConditionEnum.NEW, "loc": "Seattle", "desc": "Programmable espresso machine.", "img": "/static/images/seed_coffee_maker.jpg", "badge": None},
        {"title": "Ceramic Vases", "cat": "Home & Garden", "mat": "Glass / Ceramic", "price": 45.0, "cond": ConditionEnum.NEW, "loc": "Brooklyn", "desc": "Set of three decorative vases.", "img": "/static/images/seed_ceramic_vases.jpg", "badge": "Local Artist"},

        # Sports & Outdoors
        {"title": "Cervelo S5 Aero Bike", "cat": "Sports & Outdoors", "mat": "Mixed Materials", "price": 6500.0, "cond": ConditionEnum.EXCELLENT, "loc": "Amsterdam", "desc": "Carbon fiber aero road bicycle.", "img": "/static/images/seed_s5_bike.jpg", "badge": "Pro Gear"},
        {"title": "Mountain Bike", "cat": "Sports & Outdoors", "mat": "Metal", "price": 850.0, "cond": ConditionEnum.GOOD, "loc": "Denver", "desc": "Hardtail trail bike.", "img": "/static/images/seed_mountain_bike.jpg", "badge": None},
        {"title": "Camping Tent", "cat": "Sports & Outdoors", "mat": "Fabric / Leather", "price": 200.0, "cond": ConditionEnum.NEW, "loc": "Boulder", "desc": "4-person weatherproof tent.", "img": "/static/images/seed_camping_tent.jpg", "badge": "Outdoor"},
        {"title": "Yoga Mat", "cat": "Sports & Outdoors", "mat": "Plastic / Synthetics", "price": 30.0, "cond": ConditionEnum.NEW, "loc": "Austin", "desc": "Non-slip exercise mat.", "img": "/static/images/seed_yoga_mat.jpg", "badge": None},

        # Vehicles
        {"title": "Electric Scooter", "cat": "Vehicles", "mat": "Metal", "price": 450.0, "cond": ConditionEnum.GOOD, "loc": "San Francisco", "desc": "Commuter e-scooter, 15mph.", "img": "/static/images/seed_ev_scooter.jpg", "badge": "Eco-Friendly"},
        {"title": "Camping Van", "cat": "Vehicles", "mat": "Metal", "price": 6500.0, "cond": ConditionEnum.GOOD, "loc": "Fulda", "desc": "Camper van for sale. Ideal for trips to the mountains.", "img": "/static/images/seed_camping_van.jpg", "badge": "Adventure Awaits"},
        
        # Collectibles & Art
        {"title": "Vintage Oil Painting", "cat": "Collectibles & Art", "mat": "Mixed Materials", "price": 1200.0, "cond": ConditionEnum.GOOD, "loc": "Paris", "desc": "Original landscape painting.", "img": "/static/images/seed_oil_painting.jpg", "badge": "Original"},
        {"title": "Classic Film Camera", "cat": "Collectibles & Art", "mat": "Metal", "price": 350.0, "cond": ConditionEnum.GOOD, "loc": "Berlin", "desc": "Vintage 35mm SLR camera.", "img": "/static/images/seed_film_camera.jpg", "badge": "Tested"},
        {"title": "Rare Vinyl Record", "cat": "Collectibles & Art", "mat": "Plastic / Synthetics", "price": 75.0, "cond": ConditionEnum.EXCELLENT, "loc": "London", "desc": "First pressing classic rock album.", "img": "/static/images/seed_vinyl_record.jpg", "badge": "Rare"}
    ]

    listings = []
    
    for i, data in enumerate(listings_data):
        cat_id = next(c.id for c in categories if c.name == data["cat"])
        mat_id = next(m.id for m in materials if m.name == data["mat"])
        seller = seller1_zitadel_id if i % 2 == 0 else seller2_zitadel_id
        
        local_img = data["img"]
        
        listing = Listing(
            id=str(i + 1),
            title=data["title"],
            category_id=cat_id,
            description=data["desc"],
            price=data["price"],
            condition=data["cond"],
            location=data["loc"],
            material_id=mat_id,
            listedDate=datetime.datetime.now(datetime.timezone.utc),
            images=[Image(url=local_img), Image(url=local_img + "?alt=1")],
            badge=data["badge"],
            badgePosition="top-left" if data["badge"] else None,
            seller=seller
        )
        listings.append(listing)
        
    db.add_all(listings)
    db.commit()
    
    print(f"Successfully seeded {len(listings)} listings.")
    db.close()

if __name__ == "__main__":
    seed_data()
