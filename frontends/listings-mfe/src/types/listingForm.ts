export interface ListingImageValue {
  url: string
  file?: File
  name?: string
}

export interface ListingMutationInput {
  title: string
  categoryId: number
  materialId: number
  price: number
  condition: string
  description: string
  location: string
  images: ListingImageValue[]
}
