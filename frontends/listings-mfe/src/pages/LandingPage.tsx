import React, { useEffect, useMemo, useRef, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { Search, X } from "lucide-react";
import { Button, Card, Input, Select } from "../components/ui";
import { signInWithShell, type ShellProps } from "../lib/shellAuth";
import { listingService } from "../services/listingService";
import type { ListingPreview } from "../types/listing";

export const LandingPage = ({ shellProps }: { shellProps?: ShellProps }) => {
  const navigate = useNavigate();
  const filterSectionRef = useRef<HTMLElement | null>(null);
  const [activeCategory, setActiveCategory] = useState("ALL");
  const [searchTerm, setSearchTerm] = useState("");
  const [priceRange, setPriceRange] = useState("ALL");
  const [currentPage, setCurrentPage] = useState(1);
  const [products, setProducts] = useState<ListingPreview[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const itemsPerPage = 8;

  useEffect(() => {
    setLoading(true);
    setError(null);
    listingService
      .getListings()
      .then((data) => setProducts(data))
      .catch((err: unknown) => {
        setProducts([]);
        setError(
          err instanceof Error ? err.message : "Failed to load listings.",
        );
      })
      .finally(() => setLoading(false));
  }, []);

  const categories = useMemo(() => {
    const uniqueCategories = Array.from(
      new Set(products.map((product) => product.category)),
    );
    return ["ALL", ...uniqueCategories];
  }, [products]);

  const filteredProducts = useMemo(() => {
    return products.filter((product) => {
      const matchesCategory =
        activeCategory === "ALL" || product.category === activeCategory;
      const matchesSearch =
        searchTerm === "" ||
        product.title.toLowerCase().includes(searchTerm.toLowerCase()) ||
        product.material.toLowerCase().includes(searchTerm.toLowerCase());

      let matchesPrice = true;
      if (priceRange === "UNDER $1,000") {
        matchesPrice = product.price < 1000;
      } else if (priceRange === "$1,000 — $5,000") {
        matchesPrice = product.price >= 1000 && product.price <= 5000;
      } else if (priceRange === "$10,000+") {
        matchesPrice = product.price >= 10000;
      }

      return matchesCategory && matchesSearch && matchesPrice;
    });
  }, [activeCategory, searchTerm, priceRange, products]);

  const totalPages = Math.max(
    1,
    Math.ceil(filteredProducts.length / itemsPerPage),
  );

  useEffect(() => {
    if (currentPage > totalPages) {
      setCurrentPage(totalPages);
    }
  }, [currentPage, totalPages]);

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
    setPriceRange("ALL");
    setCurrentPage(1);
  };

  const handleStartCollecting = () => {
    filterSectionRef.current?.scrollIntoView({
      behavior: "smooth",
      block: "start",
    });
  };

  const handleBecomeSeller = async () => {
    const isAuthenticated =
      shellProps?.getAuthSnapshot?.().isAuthenticated ?? false;

    if (isAuthenticated) {
      navigate("/add");
      return;
    }

    await signInWithShell(shellProps);
  };

  if (loading) {
    return (
      <main className="min-h-screen bg-background text-foreground px-6 py-10 flex items-center justify-center">
        <p className="text-lg text-muted-foreground animate-pulse">
          Loading featured artifacts...
        </p>
      </main>
    );
  }

  if (error) {
    return (
      <main className="min-h-screen bg-background text-foreground px-6 py-10 flex items-center justify-center">
        <p className="text-lg text-destructive">{error}</p>
      </main>
    );
  }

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
                <h1 className="font-display-md font-bold text-xl md:text-3xl lg:text-4xl xl:text-5xl text-muted-foreground leading-[0.85] mb-6 md:mb-8 lg:mb-10 tracking-tight">
                  Discover Heritage.
                </h1>
                <h1 className="font-display-md font-bold text-xl md:text-3xl lg:text-4xl xl:text-5xl text-primary leading-[0.85] mb-6 md:mb-8 lg:mb-10 tracking-tight">
                  Train Sustainably.
                </h1>
                <h6 className="font-body-lg text-sm md:text-base text-foreground tracking-[0.15em]">
                  Curated second-hand artifacts, vintage decor, and timeless
                  pieces. RelicMarket connects discerning collectors with
                  sustainable treasures.
                </h6>
              </div>
              <div className="grid grid-cols-1 lg:grid-cols-2 lg:gap-6 lg:pr-32">
                <Button
                  variant="default"
                  className="w-full mt-6 md:mt-8 lg:mt-10 font-label-caps text-xs tracking-[0.2em] transition-all duration-500"
                  onClick={handleStartCollecting}
                >
                  Start Collecting
                </Button>
                <Button
                  variant="secondary"
                  className="w-full mt-6 md:mt-8 lg:mt-10 font-label-caps text-xs tracking-[0.2em] transition-all duration-500"
                  onClick={handleBecomeSeller}
                >
                  Become a Seller
                </Button>
              </div>
            </div>
            <img
              alt="Curated Artifacts & Private Sales"
              className="w-full h-full object-cover grayscale group-hover:scale-105 transition-transform duration-1000"
              src={
                "https://lh3.googleusercontent.com/aida-public/AB6AXuCVDfPZTy6TdocWAr9Po00xFEMaOeS_quxF9FdZ8_xWZN9IylywptdybpqOMHSHsOtbhGk99aI-cAG4Nc_VfE4GAiwx9pOyCNko7kA8s1pWI4KLL1XV-dfnvM1xXlNYSS2c_0Mdbl6M2NJzzx2_V5Uk2JAzm_ug2Z_chE8fvQWSrOlUXtYkcKbFRdAEt10CDY1fkpazUHZ3SXEfsBaygVFfaYrTUHHH8aS2NwSuOe9JZZoEf1werRy5SrpHdNzC2T6nws1l2zL2pUB5"
              }
            />
          </div>
        </section>
        <section
          ref={filterSectionRef}
          className="px-margin-edge max-w-container-max mx-auto py-6 md:py-8 lg:py-10 top-0 bg-surface/95 z-40 border-b border-outline-variant"
        >
          <div className="flex flex-col gap-6">
            <div className="flex flex-col gap-4 md:gap-6">
              <div className="flex flex-col sm:flex-row items-start sm:items-center gap-4 sm:gap-8 overflow-x-auto md:overflow-x-visible">
                <div className="min-w-0">
                  <span className="font-label-caps text-[9px] md:text-[10px] text-primary block mb-2 tracking-widest">
                    CATEGORY
                  </span>
                  <div className="flex gap-4 md:gap-6 overflow-x-auto md:overflow-x-visible items-center">
                    {categories.map((category) => (
                      <Button
                        key={category}
                        variant={
                          activeCategory === category ? "secondary" : "ghost"
                        }
                        size="sm"
                        className="whitespace-nowrap rounded-full border-transparent text-label-caps uppercase tracking-[0.25em]"
                        onClick={() => handleCategoryChange(category)}
                      >
                        {category}
                      </Button>
                    ))}
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={handleClearFilters}
                      className="gap-2 ml-4"
                    >
                      Clear filters
                      <X className="h-4 w-4" />
                    </Button>
                  </div>
                </div>
              </div>
            </div>

            <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_repeat(2,minmax(0,240px))]">
              <div className="min-w-0">
                <label
                  className="font-label-caps text-[9px] md:text-[10px] text-secondary-foreground block mb-2 tracking-widest"
                  htmlFor="landing-search"
                >
                  SEARCH
                </label>
                <div className="relative">
                  <Search className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-secondary-foreground" />
                  <Input
                    id="landing-search"
                    value={searchTerm}
                    onChange={handleSearchChange}
                    placeholder="Search listings, materials, or collections"
                    className="pl-10"
                  />
                </div>
              </div>
              <div>
                <label
                  className="font-label-caps text-[9px] md:text-[10px] text-secondary-foreground block mb-2 tracking-widest"
                  htmlFor="landing-price"
                >
                  PRICE RANGE
                </label>
                <Select
                  id="landing-price"
                  className="text-[11px] uppercase tracking-[0.2em]"
                  value={priceRange}
                  onChange={(e) => {
                    setPriceRange(e.target.value);
                    setCurrentPage(1);
                  }}
                >
                  <option value="ALL">ALL PRICE POINTS</option>
                  <option value="UNDER $1,000">UNDER $1,000</option>
                  <option value="$1,000 — $5,000">$1,000 — $5,000</option>
                  <option value="$10,000+">$10,000+</option>
                </Select>
              </div>
            </div>
          </div>
        </section>
        <section className="px-margin-edge max-w-container-max mx-auto py-12 md:py-16 lg:py-24">
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6 md:gap-8 lg:gap-gutter">
            {filteredProducts.length === 0 ? (
              <div className="col-span-1 md:col-span-2 lg:col-span-3 xl:col-span-4 rounded-3xl border border-dashed border-outline-variant bg-surface p-12 text-center">
                <p className="font-headline-sm text-base md:text-lg text-foreground mb-4">
                  No listings match your filters.
                </p>
                <p className="font-body-md text-sm md:text-base text-secondary-foreground mb-6">
                  Try clearing the filters or adjusting your search and price
                  range.
                </p>
                <Button variant="secondary" onClick={handleClearFilters}>
                  Clear filters
                </Button>
              </div>
            ) : (
              paginatedProducts.map((product, index) => (
                <Card
                  asChild
                  key={product.id}
                  className="group mb-8 border-0 rounded-md"
                >
                  <Link
                    to={`/listing/${product.id}`}
                    className="block overflow-hidden"
                  >
                    <div
                      className={`aspect-square bg-surface-container${index % 4 === 0 ? "" : index % 4 === 1 ? "-high" : index % 4 === 2 ? "-low" : ""} overflow-hidden relative`}
                    >
                      <img
                        alt={product.title}
                        className="w-full h-full object-cover transition-transform duration-1000"
                        src={product.image}
                      />
                    </div>
                    <div className="my-4 mx-4 text-left">
                      <h3 className="font-headline-md text-base md:text-lg lg:text-xl uppercase tracking-tight">
                        {product.title}
                      </h3>
                      <p className="font-label-caps text-[8px] md:text-[9px] text-secondary-foreground mt-1 tracking-[0.15em]">
                        {product.material}
                      </p>
                      <span className="font-body-lg text-sm md:text-base text-primary block mt-2 font-medium">
                        ${product.price.toLocaleString()}
                      </span>
                    </div>
                  </Link>
                </Card>
              ))
            )}
            {filteredProducts.length > 0 && (
              <div className="col-span-1 md:col-span-2 lg:col-span-3 xl:col-span-4 mt-2 lg:mt-4 xl:mt-6 border-t border-outline-variant pt-12 md:pt-16 lg:pt-20 flex flex-col items-center">
                <div className="flex items-center gap-8 md:gap-12 lg:gap-16 mb-2 md:mb-4 lg:mb-6">
                  <button
                    className="font-label-caps text-secondary-foreground hover:text-primary transition-colors text-[9px] md:text-[10px] tracking-widest uppercase disabled:opacity-40 disabled:cursor-not-allowed"
                    onClick={() => handlePageChange(currentPage - 1)}
                    disabled={currentPage === 1}
                  >
                    Prev
                  </button>
                  <div className="flex gap-6 md:gap-8 lg:gap-10">
                    {renderPageNumbers().map((page, index) => (
                      <React.Fragment key={index}>
                        {page === "..." ? (
                          <span className="font-label-caps text-secondary-foreground opacity-40 text-[10px] md:text-[11px]">
                            ...
                          </span>
                        ) : (
                          <button
                            className={`font-label-caps text-[10px] md:text-[11px] tracking-widest ${
                              currentPage === page
                                ? "text-primary border-b border-primary font-bold"
                                : "text-secondary-foreground hover:text-primary transition-colors"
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
                    className="font-label-caps text-secondary-foreground hover:text-primary transition-colors text-[9px] md:text-[10px] tracking-widest disabled:opacity-40 disabled:cursor-not-allowed"
                    onClick={() => handlePageChange(currentPage + 1)}
                    disabled={currentPage === totalPages}
                  >
                    Next
                  </button>
                </div>
                <span className="mt-2 md:mt-4 lg:mt-10 font-label-caps text-secondary-foreground opacity-70 uppercase tracking-[0.3em] text-[8px] md:text-[9px]">
                  Showing{" "}
                  {filteredProducts.length === 0
                    ? 0
                    : (currentPage - 1) * itemsPerPage + 1}
                  -
                  {Math.min(
                    currentPage * itemsPerPage,
                    filteredProducts.length,
                  )}{" "}
                  of {filteredProducts.length} results
                </span>
              </div>
            )}
          </div>
        </section>
      </main>
    </>
  );
};
