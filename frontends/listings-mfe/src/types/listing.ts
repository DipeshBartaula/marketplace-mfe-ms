export interface Seller {
  name: string
  avatar: string
  rating: number
  reviewsCount: number
}

export type BadgePosition = 'top-left' | 'top-right' | 'bottom-left' | 'bottom-right'

export interface ListingPreview {
  id: string
  title: string
  category: string
  material: string
  price: number
  image: string
  badge?: string | null
  badgePosition?: BadgePosition | null
}

export interface Listing {
  id: string
  category: string
  title: string
  price: number
  condition: string
  description: string
  location: string
  listedDate: string
  images: string[]
  seller: Seller
}