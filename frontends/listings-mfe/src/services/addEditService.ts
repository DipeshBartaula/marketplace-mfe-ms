import { Listing } from '../types/listing'

export interface MyListingItem {
  id: string
  category: string
  title: string
  price: number
  condition: string
  description: string
  location: string
  listedDate: string
  images: string[]
  status: 'available' | 'sold'
}

export interface MyListingItem {
  id: string
  category: string
  title: string
  price: number
  condition: string
  description: string
  location: string
  listedDate: string
  images: string[]
  status: 'available' | 'sold'
}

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
    images: ['/images/main.png', '/images/thumb1.png', '/images/thumb2.png', '/images/thumb3.png'],
    seller: {
      name: 'Eleanor Vance',
      avatar: '/images/avatar.png',
      rating: 4.9,
      reviewsCount: 128
    }
  },
  {
    id: '2',
    category: 'WATCHES',
    title: 'Aethelgard Chrono',
    price: 4200,
    condition: 'Mint Condition',
    description: 'A limited-run mechanical chronograph with a brushed steel case and sapphire crystal.',
    location: 'New York, NY',
    listedDate: '5 hours ago',
    images: ['/images/thumb1.png', '/images/thumb2.png', '/images/main.png'],
    seller: {
      name: 'Carter H.',
      avatar: '/images/avatar.png',
      rating: 4.8,
      reviewsCount: 72
    }
  },
  {
    id: '3',
    category: 'JEWELRY',
    title: 'Void Singlet Necklace',
    price: 1850,
    condition: 'Excellent Condition',
    description: 'An 18k recycled gold necklace with an elegant matte finish and modern silhouette.',
    location: 'Los Angeles, CA',
    listedDate: '1 day ago',
    images: ['/images/thumb2.png', '/images/thumb3.png', '/images/main.png'],
    seller: {
      name: 'Alina M.',
      avatar: '/images/avatar.png',
      rating: 4.7,
      reviewsCount: 54
    }
  },
  {
    id: '4',
    category: 'LEATHER',
    title: 'Monolith Brief',
    price: 950,
    condition: 'Very Good Condition',
    description: 'A full-grain calfskin briefcase with structured lines and premium hardware.',
    location: 'Austin, TX',
    listedDate: '3 days ago',
    images: ['/images/thumb3.png', '/images/thumb1.png', '/images/main.png'],
    seller: {
      name: 'Jesse L.',
      avatar: '/images/avatar.png',
      rating: 4.6,
      reviewsCount: 33
    }
  },
  {
    id: '5',
    category: 'FASHION',
    title: 'Aurum Band',
    price: 600,
    condition: 'Excellent Condition',
    description: 'A polished brass statement band featuring a sculptural profile and modern finish.',
    location: 'Chicago, IL',
    listedDate: '12 hours ago',
    images: ['/images/thumb1.png', '/images/thumb2.png', '/images/thumb3.png'],
    seller: {
      name: 'Maya R.',
      avatar: '/images/avatar.png',
      rating: 4.9,
      reviewsCount: 89
    }
  },
  {
    id: '6',
    category: 'HOME',
    title: 'Heritage Wallet',
    price: 450,
    condition: 'Like New',
    description: 'A vintage horsehide wallet with hand-stitched edges and spacious card pockets.',
    location: 'Seattle, WA',
    listedDate: '6 days ago',
    images: ['/images/thumb2.png', '/images/thumb3.png', '/images/main.png'],
    seller: {
      name: 'Noah S.',
      avatar: '/images/avatar.png',
      rating: 4.5,
      reviewsCount: 26
    }
  }
];

const BFF_BASE_URL = 'http://localhost:8080';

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
  },

  deleteListing: async (id: string): Promise<void> => {
    // Read the CSRF token from the cookie set by the BFF after login
    const csrfToken = document.cookie
      .split('; ')
      .find(row => row.startsWith('csrf='))
      ?.split('=')[1] ?? '';

    const response = await fetch(`${BFF_BASE_URL}/api/v1/listings/${id}`, {
      method: 'DELETE',
      credentials: 'include',
      headers: {
        'X-CSRF-Token': csrfToken,
      },
    });

    if (!response.ok) {
      const text = await response.text().catch(() => response.statusText);
      throw new Error(`Failed to delete listing: ${response.status} ${text}`);
    }
  },

  getMyListings: async (): Promise<MyListingItem[]> => {
    try {
      const response = await fetch(`${BFF_BASE_URL}/api/v1/listings/me`, {
        method: 'GET',
        credentials: 'include',
      });

      if (!response.ok) {
        if (response.status === 401) {
          return mockListings.map((l, i) => ({
            id: l.id,
            category: l.category,
            title: l.title,
            price: l.price,
            condition: l.condition,
            description: l.description,
            location: l.location,
            listedDate: l.listedDate,
            images: l.images,
            status: i % 3 === 0 ? 'sold' : 'available',
          }));
        }
        throw new Error(`Failed to fetch listings: ${response.status}`);
      }

      const data = await response.json();

      return data.map((item: any): MyListingItem => ({
        id: item.id,
        category: item.category,
        title: item.title,
        price: item.price,
        condition: item.condition || '',
        description: item.description || '',
        location: item.location || '',
        listedDate: item.listedDate,
        images: item.image ? [item.image] : [],
        status: item.deletedAt ? 'sold' : 'available',
      }));
    } catch (error) {
      console.error('Error fetching my listings:', error);
      return mockListings.map((l, i) => ({
        id: l.id,
        category: l.category,
        title: l.title,
        price: l.price,
        condition: l.condition,
        description: l.description,
        location: l.location,
        listedDate: l.listedDate,
        images: l.images,
        status: i % 3 === 0 ? 'sold' : 'available',
      }));
    }
  }
};
