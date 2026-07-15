import type {
  Listing,
  ListingApiResponse,
  ListingPreviewApiResponse,
  ListingPreview,
  TaxonomyOption,
} from "../types/listing";
import type { ListingMutationInput } from "../types/listingForm";

import {
  normalizeAssetUrl,
  getName,
  normalizeListing,
  requestJson,
  buildListingFormData,
  fetchMutation,
} from "../lib/listing-utils";

const API_BASE_URL = "/api/v1/listings";

export const listingService = {
  async getListings(): Promise<ListingPreview[]> {
    const data = await requestJson<ListingPreviewApiResponse[]>(
      `${API_BASE_URL}?skip=0&limit=100`,
    );

    return data.map((item) => ({
      id: item.id,
      title: item.title,
      category: getName(item.category),
      material: getName(item.material),
      price: Number(item.price),
      image: normalizeAssetUrl(
        typeof item.image === "string" ? item.image : "",
      ),
      badge: item.badge,
      badgePosition: item.badgePosition,
    }));
  },

  async getListingById(id: string): Promise<Listing> {
    const data = await requestJson<ListingApiResponse>(`${API_BASE_URL}/${id}`);
    return normalizeListing(data);
  },

  async getCategories(): Promise<TaxonomyOption[]> {
    return requestJson<TaxonomyOption[]>(`${API_BASE_URL}/categories`);
  },

  async getMaterials(): Promise<TaxonomyOption[]> {
    return requestJson<TaxonomyOption[]>(`${API_BASE_URL}/materials`);
  },

  async createListing(input: ListingMutationInput): Promise<Listing> {
    const data = await fetchMutation<ListingApiResponse>(
      `${API_BASE_URL}/`,
      "POST",
      buildListingFormData(input),
    );
    return normalizeListing(data);
  },

  async updateListing(
    id: string,
    input: ListingMutationInput,
  ): Promise<Listing> {
    const data = await fetchMutation<ListingApiResponse>(
      `${API_BASE_URL}/${id}`,
      "PUT",
      buildListingFormData(input),
    );
    return normalizeListing(data);
  },

  async getMyListings(): Promise<
    (Listing & { status: "available" | "sold" })[]
  > {
    const data = await requestJson<ListingApiResponse[]>(
      `${API_BASE_URL}/me?skip=0&limit=100`,
    );
    return data.map((item) => ({
      ...normalizeListing(item),
      status: item.deleted_at ? "sold" : "available",
    }));
  },

  async deleteListing(id: string): Promise<Listing> {
    const data = await fetchMutation<ListingApiResponse>(
      `${API_BASE_URL}/${id}`,
      "DELETE",
    );
    return normalizeListing(data);
  },
};
