import type { Listing, ListingPreview } from "../types/listing";

const BASE_URL = "http://localhost:8082"

export const listingService = {
    async getListings(): Promise<ListingPreview[]> {
        const response = await fetch(`${BASE_URL}/listings?skip=0&limit=100`)
        if (!response.ok) {
            throw new Error(`Failed to fetch listings: ${response.status}`)
        }
        const data = await response.json()

        return data.map((item: any) => ({
            id: item.id,
            title: item.title,
            category: item.category,
            material: item.material,
            price: item.price,
            image: item.images?.[0] ?? "",
            badge: item.badge,
            badgePosition: item.badgePosition,
        }))
    },

    async getListingById(id: string): Promise<Listing> {
        const response = await fetch(`${BASE_URL}/listings/${id}`)
        if (!response.ok) {
            throw new Error(`Failed to fetch listing with id ${id}: ${response.status}`)
        }
        return await response.json()
    },
}