import React, { useState, useMemo } from "react";
import { Button } from "../components/ui/button";

export const Landing = () => {
  const [activeCategory, setActiveCategory] = useState("ALL");
  const [searchTerm, setSearchTerm] = useState("");
  const [currentPage, setCurrentPage] = useState(1);
  const itemsPerPage = 8;

  const products = [
    {
      id: 1,
      title: "Aethelgard Chrono",
      category: "WATCHES",
      material: "STEEL / LIMITED",
      price: 4200,
      image:
        "https://lh3.googleusercontent.com/aida-public/AB6AXuCVDfPZTy6TdocWAr9Po00xFEMaOeS_quxF9FdZ8_xWZN9IylywptdybpqOMHSHsOtbhGk99aI-cAG4Nc_VfE4GAiwx9pOyCNko7kA8s1pWI4KLL1XV-dfnvM1xXlNYSS2c_0Mdbl6M2NJzzx2_V5Uk2JAzm_ug2Z_chE8fvQWSrOlUXtYkcKbFRdAEt10CDY1fkpazUHZ3SXEfsBaygVFfaYrTUHHH8aS2NwSuOe9JZZoEf1werRy5SrpHdNzC2T6nws1l2zL2pUB5",
      badge: "Certified",
      badgePosition: "top-left",
    },
    {
      id: 2,
      title: "Void Singlet",
      category: "JEWELRY",
      material: "18K RECYCLED GOLD",
      price: 1850,
      image:
        "https://lh3.googleusercontent.com/aida-public/AB6AXuBlg98MskyP1SnA6cT341l3WzNDruqFaWLTxedkzY5fd717OVuqBrXp5vex-hqBWptanonME7rBrBLBoiEhiFxDxJzhabPufBjUhzr9xVZYoaoebJC2CD07PZu7I88TVcpine7Qe1sy0NaIpNDviEQsWAeowgGmd8iCvz1R46pSAbP87ajPf5H4vDjrA4QFxMmraUhG_TptD-VpEM2PocwgxEruuRYzzniktiL6TT5UIG_hfe3Bju08nACuqHaIsVrqkGVlWWDmpi6K",
      badge: "Seller: @VOIDX",
      badgePosition: "top-right",
    },
    {
      id: 3,
      title: "Monolith Brief",
      category: "LEATHER",
      material: "FULL-GRAIN CALFSKIN",
      price: 950,
      image:
        "https://lh3.googleusercontent.com/aida-public/AB6AXuCURDdKLF97JdsMN5LbkkFoScLs9Zl_0CBJYHbNYzDV2sx26j5MgCNa1n-xHLI75VUFASr7BcwIpay1FUW0weHJFKOWK8z8gFp61m0iEajsq_NN9Z4aJbSbwWZ5GvabIy9CE88HVWWd1j6A7-8ctSaDzMU_CoC_-7-z_aVhxfSbk9E4nfKoC3UsYxZAx_QbGz4M6QxhV--gHzII0XBK1lFdR0YaBgCzzOgclVH1tUUWLOZw-FqGDh-2mwZzAMW3tANrRhwJZlPSgjG9",
      badge: null,
      badgePosition: null,
    },
    {
      id: 4,
      title: "Archive Ref. 9",
      category: "WATCHES",
      material: "CIRCA 1972",
      price: 2100,
      image:
        "https://lh3.googleusercontent.com/aida-public/AB6AXuC2Nj7UA96n8AU4TPqWWloDs8YQaYVXyJ4ix205MAEhE0u_HOoeAec1SPDNmpXU3L9Flji_Jh0WH9b0QpL-qjOYPQozgnMOE0Z8Y0MyT60oi1yfI0Izzf-Yx08BcQUF6dLZj6Tq87RrXNadXHz-Et_OEXpbjGKH103oGpzJNtRJjA2F_s6CEekyR8UzXTDGrUM4lz1d7tQJNDBJWo9bgKEAeTops53hKlVsKX9SVAeB9OwET9TBYC3_mshpixTWnD5ePX-5fTY3kAkt",
      badge: "Archive",
      badgePosition: "bottom-left",
    },
    {
      id: 5,
      title: "Obsidian Case",
      category: "WATCHES",
      material: "MATTE CARBON",
      price: 1250,
      image:
        "https://lh3.googleusercontent.com/aida-public/AB6AXuCVDfPZTy6TdocWAr9Po00xFEMaOeS_quxF9FdZ8_xWZN9IylywptdybpqOMHSHsOtbhGk99aI-cAG4Nc_VfE4GAiwx9pOyCNko7kA8s1pWI4KLL1XV-dfnvM1xXlNYSS2c_0Mdbl6M2NJzzx2_V5Uk2JAzm_ug2Z_chE8fvQWSrOlUXtYkcKbFRdAEt10CDY1fkpazUHZ3SXEfsBaygVFfaYrTUHHH8aS2NwSuOe9JZZoEf1werRy5SrpHdNzC2T6nws1l2zL2pUB5",
      badge: null,
      badgePosition: null,
    },
    {
      id: 6,
      title: "Aurum Band",
      category: "JEWELRY",
      material: "POLISHED BRASS",
      price: 600,
      image:
        "https://lh3.googleusercontent.com/aida-public/AB6AXuBlg98MskyP1SnA6cT341l3WzNDruqFaWLTxedkzY5fd717OVuqBrXp5vex-hqBWptanonME7rBrBLBoiEhiFxDxJzhabPufBjUhzr9xVZYoaoebJC2CD07PZu7I88TVcpine7Qe1sy0NaIpNDviEQsWAeowgGmd8iCvz1R46pSAbP87ajPf5H4vDjrA4QFxMmraUhG_TptD-VpEM2PocwgxEruuRYzzniktiL6TT5UIG_hfe3Bju08nACuqHaIsVrqkGVlWWDmpi6K",
      badge: null,
      badgePosition: null,
    },
    {
      id: 7,
      title: "Tessera Satchel",
      category: "LEATHER",
      material: "GRAINED LEATHER",
      price: 880,
      image:
        "https://lh3.googleusercontent.com/aida-public/AB6AXuCURDdKLF97JdsMN5LbkkFoScLs9Zl_0CBJYHbNYzDV2sx26j5MgCNa1n-xHLI75VUFASr7BcwIpay1FUW0weHJFKOWK8z8gFp61m0iEajsq_NN9Z4aJbSbwWZ5GvabIy9CE88HVWWd1j6A7-8ctSaDzMU_CoC_-7-z_aVhxfSbk9E4nfKoC3UsYxZAx_QbGz4M6QxhV--gHzII0XBK1lFdR0YaBgCzzOgclVH1tUUWLOZw-FqGDh-2mwZzAMW3tANrRhwJZlPSgjG9",
      badge: null,
      badgePosition: null,
    },
    {
      id: 8,
      title: "Nova Chronograph",
      category: "WATCHES",
      material: "TITANIUM / AUTOMATIC",
      price: 3800,
      image:
        "https://lh3.googleusercontent.com/aida-public/AB6AXuCVDfPZTy6TdocWAr9Po00xFEMaOeS_quxF9FdZ8_xWZN9IylywptdybpqOMHSHsOtbhGk99aI-cAG4Nc_VfE4GAiwx9pOyCNko7kA8s1pWI4KLL1XV-dfnvM1xXlNYSS2c_0Mdbl6M2NJzzx2_V5Uk2JAzm_ug2Z_chE8fvQWSrOlUXtYkcKbFRdAEt10CDY1fkpazUHZ3SXEfsBaygVFfaYrTUHHH8aS2NwSuOe9JZZoEf1werRy5SrpHdNzC2T6nws1l2zL2pUB5",
      badge: "Limited Edition",
      badgePosition: "top-left",
    },
    {
      id: 9,
      title: "Eclipse Ring",
      category: "JEWELRY",
      material: "PLATINUM / DIAMOND",
      price: 12500,
      image:
        "https://lh3.googleusercontent.com/aida-public/AB6AXuBlg98MskyP1SnA6cT341l3WzNDruqFaWLTxedkzY5fd717OVuqBrXp5vex-hqBWptanonME7rBrBLBoiEhiFxDxJzhabPufBjUhzr9xVZYoaoebJC2CD07PZu7I88TVcpine7Qe1sy0NaIpNDviEQsWAeowgGmd8iCvz1R46pSAbP87ajPf5H4vDjrA4QFxMmraUhG_TptD-VpEM2PocwgxEruuRYzzniktiL6TT5UIG_hfe3Bju08nACuqHaIsVrqkGVlWWDmpi6K",
      badge: "Museum Quality",
      badgePosition: "top-right",
    },
    {
      id: 10,
      title: "Heritage Wallet",
      category: "LEATHER",
      material: "VINTAGE HORSEHIDE",
      price: 450,
      image:
        "https://lh3.googleusercontent.com/aida-public/AB6AXuCURDdKLF97JdsMN5LbkkFoScLs9Zl_0CBJYHbNYzDV2sx26j5MgCNa1n-xHLI75VUFASr7BcwIpay1FUW0weHJFKOWK8z8gFp61m0iEajsq_NN9Z4aJbSbwWZ5GvabIy9CE88HVWWd1j6A7-8ctSaDzMU_CoC_-7-z_aVhxfSbk9E4nfKoC3UsYxZAx_QbGz4M6QxhV--gHzII0XBK1lFdR0YaBgCzzOgclVH1tUUWLOZw-FqGDh-2mwZzAMW3tANrRhwJZlPSgjG9",
      badge: null,
      badgePosition: null,
    },
    {
      id: 11,
      title: "Quantum Diver",
      category: "WATCHES",
      material: "CERAMIC / 300M",
      price: 5200,
      image:
        "https://lh3.googleusercontent.com/aida-public/AB6AXuCVDfPZTy6TdocWAr9Po00xFEMaOeS_quxF9FdZ8_xWZN9IylywptdybpqOMHSHsOtbhGk99aI-cAG4Nc_VfE4GAiwx9pOyCNko7kA8s1pWI4KLL1XV-dfnvM1xXlNYSS2c_0Mdbl6M2NJzzx2_V5Uk2JAzm_ug2Z_chE8fvQWSrOlUXtYkcKbFRdAEt10CDY1fkpazUHZ3SXEfsBaygVFfaYrTUHHH8aS2NwSuOe9JZZoEf1werRy5SrpHdNzC2T6nws1l2zL2pUB5",
      badge: "Professional",
      badgePosition: "bottom-left",
    },
    {
      id: 12,
      title: "Celestial Necklace",
      category: "JEWELRY",
      material: "WHITE GOLD / SAPPHIRE",
      price: 8900,
      image:
        "https://lh3.googleusercontent.com/aida-public/AB6AXuBlg98MskyP1SnA6cT341l3WzNDruqFaWLTxedkzY5fd717OVuqBrXp5vex-hqBWptanonME7rBrBLBoiEhiFxDxJzhabPufBjUhzr9xVZYoaoebJC2CD07PZu7I88TVcpine7Qe1sy0NaIpNDviEQsWAeowgGmd8iCvz1R46pSAbP87ajPf5H4vDjrA4QFxMmraUhG_TptD-VpEM2PocwgxEruuRYzzniktiL6TT5UIG_hfe3Bju08nACuqHaIsVrqkGVlWWDmpi6K",
      badge: "One of a Kind",
      badgePosition: "top-left",
    },
    {
      id: 13,
      title: "Executive Portfolio",
      category: "LEATHER",
      material: "CROCODILE SKIN",
      price: 3200,
      image:
        "https://lh3.googleusercontent.com/aida-public/AB6AXuCURDdKLF97JdsMN5LbkkFoScLs9Zl_0CBJYHbNYzDV2sx26j5MgCNa1n-xHLI75VUFASr7BcwIpay1FUW0weHJFKOWK8z8gFp61m0iEajsq_NN9Z4aJbSbwWZ5GvabIy9CE88HVWWd1j6A7-8ctSaDzMU_CoC_-7-z_aVhxfSbk9E4nfKoC3UsYxZAx_QbGz4M6QxhV--gHzII0XBK1lFdR0YaBgCzzOgclVH1tUUWLOZw-FqGDh-2mwZzAMW3tANrRhwJZlPSgjG9",
      badge: "Exotic",
      badgePosition: "top-right",
    },
    {
      id: 14,
      title: "Heritage Pilot",
      category: "WATCHES",
      material: "ROSE GOLD / VINTAGE",
      price: 6750,
      image:
        "https://lh3.googleusercontent.com/aida-public/AB6AXuCVDfPZTy6TdocWAr9Po00xFEMaOeS_quxF9FdZ8_xWZN9IylywptdybpqOMHSHsOtbhGk99aI-cAG4Nc_VfE4GAiwx9pOyCNko7kA8s1pWI4KLL1XV-dfnvM1xXlNYSS2c_0Mdbl6M2NJzzx2_V5Uk2JAzm_ug2Z_chE8fvQWSrOlUXtYkcKbFRdAEt10CDY1fkpazUHZ3SXEfsBaygVFfaYrTUHHH8aS2NwSuOe9JZZoEf1werRy5SrpHdNzC2T6nws1l2zL2pUB5",
      badge: "Vintage",
      badgePosition: "bottom-left",
    },
    {
      id: 15,
      title: "Diamond Studs",
      category: "JEWELRY",
      material: "PLATINUM / 2CT TOTAL",
      price: 15800,
      image:
        "https://lh3.googleusercontent.com/aida-public/AB6AXuBlg98MskyP1SnA6cT341l3WzNDruqFaWLTxedkzY5fd717OVuqBrXp5vex-hqBWptanonME7rBrBLBoiEhiFxDxJzhabPufBjUhzr9xVZYoaoebJC2CD07PZu7I88TVcpine7Qe1sy0NaIpNDviEQsWAeowgGmd8iCvz1R46pSAbP87ajPf5H4vDjrA4QFxMmraUhG_TptD-VpEM2PocwgxEruuRYzzniktiL6TT5UIG_hfe3Bju08nACuqHaIsVrqkGVlWWDmpi6K",
      badge: "Investment Grade",
      badgePosition: "top-left",
    },
    {
      id: 16,
      title: "Travel Organizer",
      category: "LEATHER",
      material: "VEGETABLE TANNED",
      price: 720,
      image:
        "https://lh3.googleusercontent.com/aida-public/AB6AXuCURDdKLF97JdsMN5LbkkFoScLs9Zl_0CBJYHbNYzDV2sx26j5MgCNa1n-xHLI75VUFASr7BcwIpay1FUW0weHJFKOWK8z8gFp61m0iEajsq_NN9Z4aJbSbwWZ5GvabIy9CE88HVWWd1j6A7-8ctSaDzMU_CoC_-7-z_aVhxfSbk9E4nfKoC3UsYxZAx_QbGz4M6QxhV--gHzII0XBK1lFdR0YaBgCzzOgclVH1tUUWLOZw-FqGDh-2mwZzAMW3tANrRhwJZlPSgjG9",
      badge: null,
      badgePosition: null,
    },
  ];

  const filteredProducts = useMemo(() => {
    return products.filter((product) => {
      const matchesCategory =
        activeCategory === "ALL" || product.category === activeCategory;
      const matchesSearch =
        searchTerm === "" ||
        product.title.toLowerCase().includes(searchTerm.toLowerCase()) ||
        product.material.toLowerCase().includes(searchTerm.toLowerCase());
      return matchesCategory && matchesSearch;
    });
  }, [activeCategory, searchTerm]);

  const totalPages = Math.ceil(filteredProducts.length / itemsPerPage);
  const paginatedProducts = useMemo(() => {
    const startIndex = (currentPage - 1) * itemsPerPage;
    const endIndex = startIndex + itemsPerPage;
    return filteredProducts.slice(startIndex, endIndex);
  }, [filteredProducts, currentPage]);

  const handleCategoryChange = (category: string) => {
    setActiveCategory(category);
    setCurrentPage(1); // Reset to first page when filtering
  };

  const handleSearchChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    setSearchTerm(e.target.value);
    setCurrentPage(1); // Reset to first page when searching
  };

  const handlePageChange = (page: number) => {
    setCurrentPage(page);
  };

  const handleClearFilters = () => {
    setActiveCategory("ALL");
    setSearchTerm("");
    setCurrentPage(1);
  };

  const renderPageNumbers = () => {
    const pages = [];
    const maxVisiblePages = 5;

    if (totalPages <= maxVisiblePages) {
      for (let i = 1; i <= totalPages; i++) {
        pages.push(i);
      }
    } else {
      if (currentPage <= 3) {
        pages.push(1, 2, 3, 4, "...", totalPages);
      } else if (currentPage >= totalPages - 2) {
        pages.push(
          1,
          "...",
          totalPages - 3,
          totalPages - 2,
          totalPages - 1,
          totalPages,
        );
      } else {
        pages.push(
          1,
          "...",
          currentPage - 1,
          currentPage,
          currentPage + 1,
          "...",
          totalPages,
        );
      }
    }

    return pages;
  };
  return (
    <>
      <main>
        <section className="px-margin-edge max-w-container-max mx-automd:pt-16 lg:pt-6 pb-8 md:pb-12">
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-16 lg:gap-36">
            <div className="gap-gutter items-end content-center">
              <div className="col-span-1 lg:col-span-8">
                <h1 className="font-display-md font-bold text-xl md:text-3xl lg:text-4xl xl:text-5xl text-black leading-[0.85] mb-6 md:mb-8 lg:mb-10 tracking-tight">
                  Discover Heritage.
                </h1>
                <h1 className="font-display-md font-bold text-xl md:text-3xl lg:text-4xl xl:text-5xl text-primary leading-[0.85] mb-6 md:mb-8 lg:mb-10 tracking-tight">
                  Train Sustainably.
                </h1>
                <h6 className="font-body-lg text-sm md:text-base text-secondary tracking-[0.15em]">
                  Curated second-hand artifacts, vintage decor, and timeless pieces. RelicMarket connects discerning collectors with sustainable treasures.
                </h6>
              </div>
              <div className="grid grid-cols-1 lg:grid-cols-2 lg:gap-6 lg:pr-32">
                <Button variant="default" className="w-full mt-6 md:mt-8 lg:mt-10 font-label-caps text-xs tracking-[0.2em] transition-all duration-500">
                  Start Collecting
                </Button>
                <Button variant="secondary" className="w-full mt-6 md:mt-8 lg:mt-10 font-label-caps text-xs tracking-[0.2em] transition-all duration-500">
                  Become a Seller
                </Button>
              </div>
            </div>
            <img
                    alt="Curated Artifacts & Private Sales"
                    className="w-full h-full object-cover grayscale group-hover:scale-105 transition-transform duration-1000"
                    src={"https://lh3.googleusercontent.com/aida-public/AB6AXuCVDfPZTy6TdocWAr9Po00xFEMaOeS_quxF9FdZ8_xWZN9IylywptdybpqOMHSHsOtbhGk99aI-cAG4Nc_VfE4GAiwx9pOyCNko7kA8s1pWI4KLL1XV-dfnvM1xXlNYSS2c_0Mdbl6M2NJzzx2_V5Uk2JAzm_ug2Z_chE8fvQWSrOlUXtYkcKbFRdAEt10CDY1fkpazUHZ3SXEfsBaygVFfaYrTUHHH8aS2NwSuOe9JZZoEf1werRy5SrpHdNzC2T6nws1l2zL2pUB5"}
                  />
          </div>
        </section>
        <section className="px-margin-edge max-w-container-max mx-auto py-6 md:py-8 lg:py-10 top-0 bg-surface/95 z-40 border-b border-outline-variant">
          <div className="flex flex-col md:flex-row flex-wrap items-start md:items-center justify-between gap-4 md:gap-gutter">
            <div className="flex flex-col sm:flex-row items-start flex-wrap sm:items-center gap-6 md:gap-12 w-full md:w-auto">
              <div className="min-w-0">
                <span className="font-label-caps text-[9px] md:text-[10px] text-secondary block mb-2 tracking-widest">
                  CATEGORY
                </span>
                <div className="flex gap-4 md:gap-6 overflow-x-auto md:overflow-x-visible">
                  <button
                    className={`whitespace-nowrap ${activeCategory === "ALL" ? "text-primary font-bold border-b border-primary" : "text-secondary hover:text-primary transition-colors"} text-label-caps`}
                    onClick={() => handleCategoryChange("ALL")}
                  >
                    ALL
                  </button>
                  <button
                    className={`whitespace-nowrap ${activeCategory === "WATCHES" ? "text-primary font-bold border-b border-primary" : "text-secondary hover:text-primary transition-colors"} text-label-caps`}
                    onClick={() => handleCategoryChange("WATCHES")}
                  >
                    WATCHES
                  </button>
                  <button
                    className={`whitespace-nowrap ${activeCategory === "JEWELRY" ? "text-primary font-bold border-b border-primary" : "text-secondary hover:text-primary transition-colors"} text-label-caps`}
                    onClick={() => handleCategoryChange("JEWELRY")}
                  >
                    JEWELRY
                  </button>
                  <button
                    className={`whitespace-nowrap ${activeCategory === "LEATHER" ? "text-primary font-bold border-b border-primary" : "text-secondary hover:text-primary transition-colors"} text-label-caps`}
                    onClick={() => handleCategoryChange("LEATHER")}
                  >
                    LEATHER
                  </button>
                </div>
              </div>
              <div className="hidden md:block h-8 md:h-10 w-px bg-outline-variant mx-2 md:mx-4"></div>
              <div className="min-w-0">
                <span className="font-label-caps text-[9px] md:text-[10px] text-secondary block mb-2 tracking-widest">
                  MEDIUM
                </span>
                <select className="bg-transparent border-none p-0 font-label-caps text-primary focus:ring-0 cursor-pointer appearance-none uppercase text-xs tracking-wider min-w-0">
                  <option>ALL MATERIALS</option>
                  <option>BRUSHED STEEL</option>
                  <option>RECYCLED GOLD</option>
                  <option>FULL-GRAIN CALFSKIN</option>
                </select>
              </div>
              <div className="hidden md:block h-8 md:h-10 w-px bg-outline-variant mx-2 md:mx-4"></div>
              <div className="min-w-0">
                <span className="font-label-caps text-[9px] md:text-[10px] text-secondary block mb-2 tracking-widest">
                  PRICE RANGE
                </span>
                <select className="bg-transparent border-none p-0 font-label-caps text-primary focus:ring-0 cursor-pointer appearance-none uppercase text-xs tracking-wider min-w-0">
                  <option>ALL PRICE POINTS</option>
                  <option>UNDER $1,000</option>
                  <option>$1,000 — $5,000</option>
                  <option>$10,000+</option>
                </select>
              </div>
            </div>
            <div
              className="flex items-center gap-2 font-label-caps text-[9px] md:text-[10px] text-primary cursor-pointer hover:opacity-60 transition-opacity tracking-widest mt-2 md:mt-0"
              onClick={handleClearFilters}
            >
              <span>CLEAR FILTERS</span>
              <span
                className="material-symbols-outlined text-sm"
                data-icon="close"
              >
                close
              </span>
            </div>
          </div>
        </section>
        <section className="px-margin-edge max-w-container-max mx-auto py-12 md:py-16 lg:py-24">
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6 md:gap-8 lg:gap-gutter">
            {paginatedProducts.map((product, index) => (
              <div
                key={product.id}
                className="group cursor-crosshair mb-8 md:mb-12 lg:mb-16 xl:mb-24"
              >
                <div
                  className={`aspect-[4/5] bg-surface-container${index % 4 === 0 ? "" : index % 4 === 1 ? "-high" : index % 4 === 2 ? "-low" : ""} overflow-hidden relative`}
                >
                  {product.badge && (
                    <div
                      className={`absolute ${product.badgePosition === "top-left" ? "top-4 left-4" : product.badgePosition === "top-right" ? "top-4 right-4" : "bottom-4 left-4"} z-10 ${product.badgePosition === "top-right" ? "bg-white/90 backdrop-blur-sm text-primary" : "bg-primary text-on-primary"} font-label-caps text-[8px] md:text-[9px] px-3 md:px-4 py-1 md:py-1.5 tracking-widest uppercase`}
                    >
                      {product.badge}
                    </div>
                  )}
                  <img
                    alt={product.title}
                    className="w-full h-full object-cover grayscale group-hover:scale-105 transition-transform duration-1000"
                    src={product.image}
                  />
                </div>
                <div className="mt-4 md:mt-6">
                  <h3 className="font-headline-md text-base md:text-lg lg:text-xl uppercase tracking-tight">
                    {product.title}
                  </h3>
                  <p className="font-label-caps text-[8px] md:text-[9px] text-secondary mt-1 tracking-[0.15em]">
                    {product.material}
                  </p>
                  <span className="font-body-lg text-sm md:text-base text-primary block mt-2 font-medium">
                    ${product.price.toLocaleString()}
                  </span>
                </div>
              </div>
            ))}
            <div className="col-span-1 md:col-span-2 lg:col-span-3 xl:col-span-4 mt-2 lg:mt-4 xl:mt-6 border-t border-outline-variant pt-12 md:pt-16 lg:pt-20 flex flex-col items-center">
              <div className="flex items-center gap-8 md:gap-12 lg:gap-16 mb-2 md:mb-4 lg:mb-6">
                <button
                  className="font-label-caps text-secondary hover:text-primary transition-colors text-[9px] md:text-[10px] tracking-widest uppercase disabled:opacity-40 disabled:cursor-not-allowed"
                  onClick={() => handlePageChange(currentPage - 1)}
                  disabled={currentPage === 1}
                >
                  Prev
                </button>
                <div className="flex gap-6 md:gap-8 lg:gap-10">
                  {renderPageNumbers().map((page, index) => (
                    <React.Fragment key={index}>
                      {page === "..." ? (
                        <span className="font-label-caps text-secondary opacity-40 text-[10px] md:text-[11px]">
                          ...
                        </span>
                      ) : (
                        <button
                          className={`font-label-caps text-[10px] md:text-[11px] tracking-widest ${
                            currentPage === page
                              ? "text-primary border-b border-primary font-bold"
                              : "text-secondary hover:text-primary transition-colors"
                          }`}
                          onClick={() => handlePageChange(page as number)}
                        >
                          {page}
                        </button>
                      )}
                    </React.Fragment>
                  ))}
                </div>
                <button
                  className="font-label-caps text-secondary hover:text-primary transition-colors text-[9px] md:text-[10px] tracking-widest disabled:opacity-40 disabled:cursor-not-allowed"
                  onClick={() => handlePageChange(currentPage + 1)}
                  disabled={currentPage === totalPages}
                >
                  Next
                </button>
              </div>
              <button className="px-16 md:px-24 lg:px-32 py-2 md:py-4 lg:py-6 font-label-caps text-xs tracking-[0.2em] hover:bg-surface transition-all duration-500">
                Load More Artifacts
              </button>
              <span className="mt-2 md:mt-4 lg:mt-10 font-label-caps text-secondary opacity-50 uppercase tracking-[0.3em] text-[8px] md:text-[9px]">
                Showing {(currentPage - 1) * itemsPerPage + 1}-
                {Math.min(currentPage * itemsPerPage, filteredProducts.length)}{" "}
                of {filteredProducts.length} results
              </span>
            </div>
          </div>
        </section>
      </main>
    </>
  );
};
