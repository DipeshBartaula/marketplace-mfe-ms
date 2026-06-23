import { ListingPreview } from "../types/listing";
import { requestJson } from "./listingService";
import { normalizeAssetUrl } from "../lib/listing-utils";

export const favoritesService = {
async getAll(): Promise<ListingPreview[]> {
  const data = await requestJson<any[]>("/api/v1/favorites", {
    credentials: "include",
    includeCsrf: true,
  });

  return data.map(item => ({
    id: item.id,
    title: item.title,
    category: item.category,
    material: item.material,
    price: Number(item.price),
    image: normalizeAssetUrl(item.image), 
    badge: item.badge,
    badgePosition: item.badgePosition,
  }));
},
  

  async add(id: string): Promise<void> {
    await requestJson(`/api/v1/favorites/${id}`, {
      method: "POST",
      includeCsrf: true,
      credentials: "include",
    });
  },

  async remove(id: string): Promise<void> {
    await requestJson(`/api/v1/favorites/${id}`, {
      method: "DELETE",
      includeCsrf: true,
      credentials: "include",
    });
  },

  async toggle(id: string): Promise<boolean> {
    const items = await this.getAll();

    const exists = items.some((item) => item.id === id);

    if (exists) {
      await this.remove(id);
      return false;
    }

    await this.add(id);
    return true;
  },

  async isFavorite(id: string): Promise<boolean> {
    const items = await this.getAll();
    return items.some((item) => item.id === id);
  },

  async getFavoriteListings(listingService: any) {
    const ids = await this.getAll();
    const all = await listingService.getListings();
    return all.filter((l: any) => ids.includes(l.id));
  },
};
