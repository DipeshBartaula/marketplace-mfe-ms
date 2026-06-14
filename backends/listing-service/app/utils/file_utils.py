import os
import shutil
import urllib.request
from typing import List
from fastapi import UploadFile
from app.utils.constants import UPLOAD_DIR, get_static_image_url
from app.utils.id_utils import generate_uuid

def download_image_locally(url: str, filename: str) -> str:
    os.makedirs(UPLOAD_DIR, exist_ok=True)
    filepath = os.path.join(UPLOAD_DIR, filename)
    
    if not os.path.exists(filepath):
        print(f"Downloading {filename}...")
        try:
            urllib.request.urlretrieve(url, filepath)
        except Exception as e:
            print(f"Failed to download {filename}: {e}")
    
    return get_static_image_url(filename)

def save_upload_files(files: List[UploadFile]) -> List[str]:
    urls = []
    os.makedirs(UPLOAD_DIR, exist_ok=True)
        
    for file in files:
        if file.filename:
            ext = file.filename.split('.')[-1] if '.' in file.filename else 'jpg'
            filename = f"{generate_uuid()}.{ext}"
            filepath = os.path.join(UPLOAD_DIR, filename)
            
            with open(filepath, "wb") as buffer:
                shutil.copyfileobj(file.file, buffer)
                
            urls.append(get_static_image_url(filename))
    return urls
