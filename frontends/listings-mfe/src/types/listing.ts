export interface TaxonomyOption {
  id: number
  name: string
}

export interface ListingImageAsset {
  id: number
  url: string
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
  status?: "available" | "sold"
}

export interface Listing {
  id: string
  categoryId: number
  category: string
  materialId: number
  material: string
  title: string
  price: number
  condition: string
  description: string
  location: string
  listedDate: string
  images: string[]
  sellerId: string               
  seller: Seller  
  deletedAt?: string | null
}

export interface ListingApiResponse {
  id: string
  categoryId?: number
  materialId?: number
  category_id?: number
  material_id?: number
  category: string | TaxonomyOption
  material: string | TaxonomyOption
  title: string
  price: number | string
  condition: string
  description?: string
  location: string
  listedDate: string
  images: Array<string | ListingImageAsset>
  seller: string                  
  seller_details: Seller
  badge?: string | null
  badgePosition?: BadgePosition | null
  deleted_at?: string | null
}

export interface ListingPreviewApiResponse {
  id: string
  title: string
  category: string | TaxonomyOption
  material: string | TaxonomyOption
  price: number | string
  image: string
  badge?: string | null
  badgePosition?: BadgePosition | null
}

export interface Seller {
  id: string
  first_name: string
  last_name: string
  email: string
  phone: string

  avatar?: string
  rating?: number
  reviewsCount?: number
  followers?: number
  since?: string
  location?: string
}



