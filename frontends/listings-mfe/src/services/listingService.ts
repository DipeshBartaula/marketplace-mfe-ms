export interface Seller {
  name: string
  avatar: string
  rating: number
  reviewsCount: number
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

export const listingService = {
  getListingById: async (id: string): Promise<Listing> => {
    // Simulate a network delay
    return new Promise((resolve) => {
      setTimeout(() => {
        resolve({
          id,
          category: 'ANTIQUES & COLLECTIBLES',
          title: 'Remington Standard Vintage Typewriter',
          price: 85,
          condition: 'Excellent Condition',
          description: 'A beautifully preserved Remington Standard from the 1930s. All keys are functional, and the carriage moves smoothly. It features original glass keys and has been recently oiled. Perfect for collectors or writers looking for an authentic analog experience.',
          location: 'Portland, OR (Local Meetup Only)',
          listedDate: '2 days ago',
          images: [
            'http://localhost:7001/images/main.png',
            'http://localhost:7001/images/thumb1.png',
            'http://localhost:7001/images/thumb2.png',
            'http://localhost:7001/images/thumb3.png',
            'http://localhost:7001/images/thumb1.png',
            'http://localhost:7001/images/thumb2.png'
          ],
          seller: {
            name: 'Eleanor Vance',
            avatar: 'http://localhost:7001/images/avatar.png',
            rating: 4.9,
            reviewsCount: 128
          }
        })
      }, 500)
    })
  },
}
