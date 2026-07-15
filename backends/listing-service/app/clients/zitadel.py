import os
import requests
import logging

logger = logging.getLogger(__name__)

class ZitadelClient:
    def __init__(self):
        self.issuer_url = os.getenv("ZITADEL_ISSUER_URL", "").rstrip("/")
        self.machine_token = os.getenv("ZITADEL_MACHINE_TOKEN", "")
        self.base_url = f"{self.issuer_url}/management/v1"

    def get_user_by_id(self, user_id: str) -> dict:
        if not self.issuer_url or not self.machine_token:
            logger.warning("ZITADEL_ISSUER_URL or ZITADEL_MACHINE_TOKEN is not set. Cannot fetch user details.")
            return None

        url = f"{self.base_url}/users/{user_id}"
        headers = {
            "Authorization": f"Bearer {self.machine_token}",
            "Accept": "application/json"
        }

        try:
            response = requests.get(url, headers=headers, timeout=5.0)
            response.raise_for_status()
            data = response.json()
            
            # Extract user information from the Zitadel response
            user_data = data.get("user", {})
            profile = user_data.get("human", {}).get("profile", {})
            
            # Try to build a fallback if it's a machine user (though sellers are likely humans)
            if not profile and user_data.get("machine"):
                profile = {"displayName": user_data.get("machine").get("name")}
                
            # If still no profile, fallback to the username
            if not profile:
                profile = {"displayName": user_data.get("userName")}

            return {
                "id": user_id,
                "email": user_data.get("human", {}).get("email", {}).get("email"),
                "first_name": profile.get("firstName"),
                "last_name": profile.get("lastName"),
                "phone": user_data.get("human", {}).get("phone", {}).get("phone"),
                "avatar_url": profile.get("avatarUrl")
            }
        except Exception as e:
            logger.error(f"Failed to fetch user {user_id} from Zitadel: {str(e)}")
            # Fallback to dummy data for seeded users not present in Zitadel
            return {
                "id": user_id,
                "email": "seeded-user@example.com",
                "first_name": "Seeded",
                "last_name": "User",
                "phone": "+1234567890",
                "avatar_url": None
            }
