import { ListingPreview, Seller, ListingApiResponse } from "../types/listing";
import { requestJson } from "./listingService";
import { normalizeAssetUrl } from "../lib/listing-utils";

export const sellerService = {
  async getSellerProfile(sellerId: string): Promise<Seller> {
    const listings = await requestJson<ListingApiResponse[]>(
      `/api/v1/listings/seller/${sellerId}`
    );

    if (!listings.length) throw new Error("Seller not found");

    const fullListing = await requestJson<ListingApiResponse>(
      `/api/v1/listings/${listings[0].id}`
    );

    const details = fullListing.seller_details;

    return {
      ...details,
      avatar: normalizeAssetUrl(details.first_name.charAt(0).toUpperCase()),
      rating: 4.8,
      reviewsCount: 42,
      followers: 120,
      since: "2024",
      location: fullListing.location,
    };
  },

  async getSellerListings(sellerId: string): Promise<ListingPreview[]> {
    const data = await requestJson<any[]>(
      `/api/v1/listings/seller/${sellerId}`
    );

    return data.map(item => ({
      id: item.id,
      title: item.title,
      category: typeof item.category === "string" ? item.category : item.category.name,
      material: typeof item.material === "string" ? item.material : item.material.name,
      price: Number(item.price),
      image: normalizeAssetUrl(item.images?.[0] ||  ""),
      badge: item.badge,
      badgePosition: item.badgePosition,
      status: item.deleted_at ? "sold" : "available",
    }));
  },
};
