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

export const listingService = {
  getFeaturedListings: async (): Promise<ListingPreview[]> => {
    return new Promise((resolve) => {
      setTimeout(() => {
        resolve([
          {
            id: '1',
            title: 'Aethelgard Chrono',
            category: 'WATCHES',
            material: 'STEEL / LIMITED',
            price: 4200,
            image:
              'https://lh3.googleusercontent.com/aida-public/AB6AXuCVDfPZTy6TdocWAr9Po00xFEMaOeS_quxF9FdZ8_xWZN9IylywptdybpqOMHSHsOtbhGk99aI-cAG4Nc_VfE4GAiwx9pOyCNko7kA8s1pWI4KLL1XV-dfnvM1xXlNYSS2c_0Mdbl6M2NJzzx2_V5Uk2JAzm_ug2Z_chE8fvQWSrOlUXtYkcKbFRdAEt10CDY1fkpazUHZ3SXEfsBaygVFfaYrTUHHH8aS2NwSuOe9JZZoEf1werRy5SrpHdNzC2T6nws1l2zL2pUB5',
            badge: 'Certified',
            badgePosition: 'top-left',
          },
          {
            id: '2',
            title: 'Void Singlet',
            category: 'JEWELRY',
            material: '18K RECYCLED GOLD',
            price: 1850,
            image:
              'https://lh3.googleusercontent.com/aida-public/AB6AXuBlg98MskyP1SnA6cT341l3WzNDruqFaWLTxedkzY5fd717OVuqBrXp5vex-hqBWptanonME7rBrBLBoiEhiFxDxJzhabPufBjUhzr9xVZYoaoebJC2CD07PZu7I88TVcpine7Qe1sy0NaIpNDviEQsWAeowgGmd8iCvz1R46pSAbP87ajPf5H4vDjrA4QFxMmraUhG_TptD-VpEM2PocwgxEruuRYzzniktiL6TT5UIG_hfe3Bju08nACuqHaIsVrqkGVlWWDmpi6K',
            badge: 'Seller: @VOIDX',
            badgePosition: 'top-right',
          },
          {
            id: '3',
            title: 'Monolith Brief',
            category: 'LEATHER',
            material: 'FULL-GRAIN CALFSKIN',
            price: 950,
            image:
              'https://lh3.googleusercontent.com/aida-public/AB6AXuCURDdKLF97JdsMN5LbkkFoScLs9Zl_0CBJYHbNYzDV2sx26j5MgCNa1n-xHLI75VUFASr7BcwIpay1FUW0weHJFKOWK8z8gFp61m0iEajsq_NN9Z4aJbSbwWZ5GvabIy9CE88HVWWd1j6A7-8ctSaDzMU_CoC_-7-z_aVhxfSbk9E4nfKoC3UsYxZAx_QbGz4M6QxhV--gHzII0XBK1lFdR0YaBgCzzOgclVH1tUUWLOZw-FqGDh-2mwZzAMW3tANrRhwJZlPSgjG9',
            badge: null,
            badgePosition: null,
          },
          {
            id: '4',
            title: 'Archive Ref. 9',
            category: 'WATCHES',
            material: 'CIRCA 1972',
            price: 2100,
            image:
              'https://lh3.googleusercontent.com/aida-public/AB6AXuC2Nj7UA96n8AU4TPqWWloDs8YQaYVXyJ4ix205MAEhE0u_HOoeAec1SPDNmpXU3L9Flji_Jh0WH9b0QpL-qjOYPQozgnMOE0Z8Y0MyT60oi1yfI0Izzf-Yx08BcQUF6dLZj6Tq87RrXNadXHz-Et_OEXpbjGKH103oGpzJNtRJjA2F_s6CEekyR8UzXTDGrUM4lz1d7tQJNDBJWo9bgKEAeTops53hKlVsKX9SVAeB9OwET9TBYC3_mshpixTWnD5ePX-5fTY3kAkt',
            badge: 'Archive',
            badgePosition: 'bottom-left',
          },
          {
            id: '5',
            title: 'Obsidian Case',
            category: 'WATCHES',
            material: 'MATTE CARBON',
            price: 1250,
            image:
              'https://lh3.googleusercontent.com/aida-public/AB6AXuCVDfPZTy6TdocWAr9Po00xFEMaOeS_quxF9FdZ8_xWZN9IylywptdybpqOMHSHsOtbhGk99aI-cAG4Nc_VfE4GAiwx9pOyCNko7kA8s1pWI4KLL1XV-dfnvM1xXlNYSS2c_0Mdbl6M2NJzzx2_V5Uk2JAzm_ug2Z_chE8fvQWSrOlUXtYkcKbFRdAEt10CDY1fkpazUHZ3SXEfsBaygVFfaYrTUHHH8aS2NwSuOe9JZZoEf1werRy5SrpHdNzC2T6nws1l2zL2pUB5',
            badge: null,
            badgePosition: null,
          },
          {
            id: '6',
            title: 'Aurum Band',
            category: 'JEWELRY',
            material: 'POLISHED BRASS',
            price: 600,
            image:
              'https://lh3.googleusercontent.com/aida-public/AB6AXuBlg98MskyP1SnA6cT341l3WzNDruqFaWLTxedkzY5fd717OVuqBrXp5vex-hqBWptanonME7rBrBLBoiEhiFxDxJzhabPufBjUhzr9xVZYoaoebJC2CD07PZu7I88TVcpine7Qe1sy0NaIpNDviEQsWAeowgGmd8iCvz1R46pSAbP87ajPf5H4vDjrA4QFxMmraUhG_TptD-VpEM2PocwgxEruuRYzzniktiL6TT5UIG_hfe3Bju08nACuqHaIsVrqkGVlWWDmpi6K',
            badge: null,
            badgePosition: null,
          },
          {
            id: '7',
            title: 'Tessera Satchel',
            category: 'LEATHER',
            material: 'GRAINED LEATHER',
            price: 880,
            image:
              'https://lh3.googleusercontent.com/aida-public/AB6AXuCURDdKLF97JdsMN5LbkkFoScLs9Zl_0CBJYHbNYzDV2sx26j5MgCNa1n-xHLI75VUFASr7BcwIpay1FUW0weHJFKOWK8z8gFp61m0iEajsq_NN9Z4aJbSbwWZ5GvabIy9CE88HVWWd1j6A7-8ctSaDzMU_CoC_-7-z_aVhxfSbk9E4nfKoC3UsYxZAx_QbGz4M6QxhV--gHzII0XBK1lFdR0YaBgCzzOgclVH1tUUWLOZw-FqGDh-2mwZzAMW3tANrRhwJZlPSgjG9',
            badge: null,
            badgePosition: null,
          },
          {
            id: '8',
            title: 'Nova Chronograph',
            category: 'WATCHES',
            material: 'TITANIUM / AUTOMATIC',
            price: 3800,
            image:
              'https://lh3.googleusercontent.com/aida-public/AB6AXuCVDfPZTy6TdocWAr9Po00xFEMaOeS_quxF9FdZ8_xWZN9IylywptdybpqOMHSHsOtbhGk99aI-cAG4Nc_VfE4GAiwx9pOyCNko7kA8s1pWI4KLL1XV-dfnvM1xXlNYSS2c_0Mdbl6M2NJzzx2_V5Uk2JAzm_ug2Z_chE8fvQWSrOlUXtYkcKbFRdAEt10CDY1fkpazUHZ3SXEfsBaygVFfaYrTUHHH8aS2NwSuOe9JZZoEf1werRy5SrpHdNzC2T6nws1l2zL2pUB5',
            badge: 'Limited Edition',
            badgePosition: 'top-left',
          },
          {
            id: '9',
            title: 'Eclipse Ring',
            category: 'JEWELRY',
            material: 'PLATINUM / DIAMOND',
            price: 12500,
            image:
              'https://lh3.googleusercontent.com/aida-public/AB6AXuBlg98MskyP1SnA6cT341l3WzNDruqFaWLTxedkzY5fd717OVuqBrXp5vex-hqBWptanonME7rBrBLBoiEhiFxDxJzhabPufBjUhzr9xVZYoaoebJC2CD07PZu7I88TVcpine7Qe1sy0NaIpNDviEQsWAeowgGmd8iCvz1R46pSAbP87ajPf5H4vDjrA4QFxMmraUhG_TptD-VpEM2PocwgxEruuRYzzniktiL6TT5UIG_hfe3Bju08nACuqHaIsVrqkGVlWWDmpi6K',
            badge: 'Museum Quality',
            badgePosition: 'top-right',
          },
          {
            id: '10',
            title: 'Heritage Wallet',
            category: 'LEATHER',
            material: 'VINTAGE HORSEHIDE',
            price: 450,
            image:
              'https://lh3.googleusercontent.com/aida-public/AB6AXuCURDdKLF97JdsMN5LbkkFoScLs9Zl_0CBJYHbNYzDV2sx26j5MgCNa1n-xHLI75VUFASr7BcwIpay1FUW0weHJFKOWK8z8gFp61m0iEajsq_NN9Z4aJbSbwWZ5GvabIy9CE88HVWWd1j6A7-8ctSaDzMU_CoC_-7-z_aVhxfSbk9E4nfKoC3UsYxZAx_QbGz4M6QxhV--gHzII0XBK1lFdR0YaBgCzzOgclVH1tUUWLOZw-FqGDh-2mwZzAMW3tANrRhwJZlPSgjG9',
            badge: null,
            badgePosition: null,
          },
          {
            id: '11',
            title: 'Quantum Diver',
            category: 'WATCHES',
            material: 'CERAMIC / 300M',
            price: 5200,
            image:
              'https://lh3.googleusercontent.com/aida-public/AB6AXuCVDfPZTy6TdocWAr9Po00xFEMaOeS_quxF9FdZ8_xWZN9IylywptdybpqOMHSHsOtbhGk99aI-cAG4Nc_VfE4GAiwx9pOyCNko7kA8s1pWI4KLL1XV-dfnvM1xXlNYSS2c_0Mdbl6M2NJzzx2_V5Uk2JAzm_ug2Z_chE8fvQWSrOlUXtYkcKbFRdAEt10CDY1fkpazUHZ3SXEfsBaygVFfaYrTUHHH8aS2NwSuOe9JZZoEf1werRy5SrpHdNzC2T6nws1l2zL2pUB5',
            badge: 'Professional',
            badgePosition: 'bottom-left',
          },
          {
            id: '12',
            title: 'Celestial Necklace',
            category: 'JEWELRY',
            material: 'WHITE GOLD / SAPPHIRE',
            price: 8900,
            image:
              'https://lh3.googleusercontent.com/aida-public/AB6AXuBlg98MskyP1SnA6cT341l3WzNDruqFaWLTxedkzY5fd717OVuqBrXp5vex-hqBWptanonME7rBrBLBoiEhiFxDxJzhabPufBjUhzr9xVZYoaoebJC2CD07PZu7I88TVcpine7Qe1sy0NaIpNDviEQsWAeowgGmd8iCvz1R46pSAbP87ajPf5H4vDjrA4QFxMmraUhG_TptD-VpEM2PocwgxEruuRYzzniktiL6TT5UIG_hfe3Bju08nACuqHaIsVrqkGVlWWDmpi6K',
            badge: 'One of a Kind',
            badgePosition: 'top-left',
          },
          {
            id: '13',
            title: 'Executive Portfolio',
            category: 'LEATHER',
            material: 'CROCODILE SKIN',
            price: 3200,
            image:
              'https://lh3.googleusercontent.com/aida-public/AB6AXuCURDdKLF97JdsMN5LbkkFoScLs9Zl_0CBJYHbNYzDV2sx26j5MgCNa1n-xHLI75VUFASr7BcwIpay1FUW0weHJFKOWK8z8gFp61m0iEajsq_NN9Z4aJbSbwWZ5GvabIy9CE88HVWWd1j6A7-8ctSaDzMU_CoC_-7-z_aVhxfSbk9E4nfKoC3UsYxZAx_QbGz4M6QxhV--gHzII0XBK1lFdR0YaBgCzzOgclVH1tUUWLOZw-FqGDh-2mwZzAMW3tANrRhwJZlPSgjG9',
            badge: 'Exotic',
            badgePosition: 'top-right',
          },
          {
            id: '14',
            title: 'Heritage Pilot',
            category: 'WATCHES',
            material: 'ROSE GOLD / VINTAGE',
            price: 6750,
            image:
              'https://lh3.googleusercontent.com/aida-public/AB6AXuCVDfPZTy6TdocWAr9Po00xFEMaOeS_quxF9FdZ8_xWZN9IylywptdybpqOMHSHsOtbhGk99aI-cAG4Nc_VfE4GAiwx9pOyCNko7kA8s1pWI4KLL1XV-dfnvM1xXlNYSS2c_0Mdbl6M2NJzzx2_V5Uk2JAzm_ug2Z_chE8fvQWSrOlUXtYkcKbFRdAEt10CDY1fkpazUHZ3SXEfsBaygVFfaYrTUHHH8aS2NwSuOe9JZZoEf1werRy5SrpHdNzC2T6nws1l2zL2pUB5',
            badge: 'Vintage',
            badgePosition: 'bottom-left',
          },
          {
            id: '15',
            title: 'Diamond Studs',
            category: 'JEWELRY',
            material: 'PLATINUM / 2CT TOTAL',
            price: 15800,
            image:
              'https://lh3.googleusercontent.com/aida-public/AB6AXuBlg98MskyP1SnA6cT341l3WzNDruqFaWLTxedkzY5fd717OVuqBrXp5vex-hqBWptanonME7rBrBLBoiEhiFxDxJzhabPufBjUhzr9xVZYoaoebJC2CD07PZu7I88TVcpine7Qe1sy0NaIpNDviEQsWAeowgGmd8iCvz1R46pSAbP87ajPf5H4vDjrA4QFxMmraUhG_TptD-VpEM2PocwgxEruuRYzzniktiL6TT5UIG_hfe3Bju08nACuqHaIsVrqkGVlWWDmpi6K',
            badge: 'Investment Grade',
            badgePosition: 'top-left',
          },
          {
            id: '16',
            title: 'Travel Organizer',
            category: 'LEATHER',
            material: 'VEGETABLE TANNED',
            price: 720,
            image:
              'https://lh3.googleusercontent.com/aida-public/AB6AXuCURDdKLF97JdsMN5LbkkFoScLs9Zl_0CBJYHbNYzDV2sx26j5MgCNa1n-xHLI75VUFASr7BcwIpay1FUW0weHJFKOWK8z8gFp61m0iEajsq_NN9Z4aJbSbwWZ5GvabIy9CE88HVWWd1j6A7-8ctSaDzMU_CoC_-7-z_aVhxfSbk9E4nfKoC3UsYxZAx_QbGz4M6QxhV--gHzII0XBK1lFdR0YaBgCzzOgclVH1tUUWLOZw-FqGDh-2mwZzAMW3tANrRhwJZlPSgjG9',
            badge: null,
            badgePosition: null,
          },
        ])
      }, 500)
    })
  },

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
