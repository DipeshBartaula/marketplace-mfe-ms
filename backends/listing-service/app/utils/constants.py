import os

UPLOAD_DIR = "uploads/images"
STATIC_MOUNT_PATH = "/static"
STATIC_DIR = "uploads"
STATIC_IMAGES_PATH = "/static/images"

def get_static_image_url(filename: str) -> str:
    return f"{STATIC_IMAGES_PATH}/{filename}"
