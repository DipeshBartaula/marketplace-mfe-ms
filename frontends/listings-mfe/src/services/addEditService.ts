import { Listing } from './listingService';

let mockListings: Listing[] = [
  {
    id: '1',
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
  }
];

export const addEditService = {
  getListingById: async (id: string): Promise<Listing> => {
    return new Promise((resolve, reject) => {
      setTimeout(() => {
        const listing = mockListings.find(l => l.id === id);
        if (listing) {
          resolve(listing);
        } else {
          reject(new Error('Listing not found'));
        }
      }, 500)
    })
  },
  
  createListing: async (listingData: Omit<Listing, 'id' | 'seller' | 'listedDate'>): Promise<Listing> => {
    return new Promise((resolve) => {
      setTimeout(() => {
        const newListing: Listing = {
          ...listingData,
          id: Math.random().toString(36).substring(2, 9),
          listedDate: 'Just now',
          seller: {
            name: 'Eleanor Vance', 
            avatar: 'http://localhost:7001/images/avatar.png',
            rating: 4.9,
            reviewsCount: 128
          }
        };
        mockListings.push(newListing);
        resolve(newListing);
      }, 500);
    });
  },

  updateListing: async (id: string, listingData: Partial<Listing>): Promise<Listing> => {
    return new Promise((resolve, reject) => {
      setTimeout(() => {
        const index = mockListings.findIndex(l => l.id === id);
        if (index !== -1) {
          mockListings[index] = { ...mockListings[index], ...listingData };
          resolve(mockListings[index]);
        } else {
          reject(new Error('Listing not found'));
        }
      }, 500);
    });
  }
};
