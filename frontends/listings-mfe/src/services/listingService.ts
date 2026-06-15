import type { Listing, ListingPreview } from "../types/listing";

const BASE_URL = "http://localhost:8000"

const getName = (value: any): string => {
    if (typeof value === "string") return value
    return value?.name ?? ""
}

const normalizeAssetUrl = (url: string): string => {
    if (!url) return ""
    if (/^(?:https?:|data:|blob:)/.test(url)) return url
    return new URL(url, BASE_URL).toString()
}

const getImageUrl = (item: any): string => {
    if (typeof item.image === "string") return normalizeAssetUrl(item.image)
    if (!Array.isArray(item.images)) return ""

    const firstImage = item.images[0]
    if (!firstImage) return ""
    if (typeof firstImage === "string") return normalizeAssetUrl(firstImage)
    return normalizeAssetUrl(firstImage.url ?? "")
}

const getImageUrls = (item: any): string[] => {
    if (!Array.isArray(item.images)) return []

    return item.images
        .map((image: any) => (typeof image === "string" ? image : image?.url ?? ""))
        .map(normalizeAssetUrl)
        .filter(Boolean)
}

const normalizeListing = (item: any): Listing => ({
    id: item.id,
    category: getName(item.category),
    title: item.title,
    price: item.price,
    condition: item.condition,
    description: item.description,
    location: item.location,
    listedDate: item.listedDate,
    images: getImageUrls(item),
    seller:
        typeof item.seller === "string"
            ? {
                  name: item.seller,
                  avatar: "",
                  rating: 0,
                  reviewsCount: 0,
              }
            : item.seller,
})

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
            category: getName(item.category),
            material: getName(item.material),
            price: item.price,
            image: getImageUrl(item),
            badge: item.badge,
            badgePosition: item.badgePosition,
        }))
    },

    async getListingById(id: string): Promise<Listing> {
        const response = await fetch(`${BASE_URL}/listings/${id}`)
        if (!response.ok) {
            throw new Error(`Failed to fetch listing with id ${id}: ${response.status}`)
        }
        const data = await response.json()
        return normalizeListing(data)
    },
}
