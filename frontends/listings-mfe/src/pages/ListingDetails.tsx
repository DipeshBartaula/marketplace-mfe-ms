import { useEffect, useState } from "react";
import { useParams, useNavigate } from "react-router-dom";
import {
  MessageSquare,
  Heart,
  Star,
  X,
  ChevronLeft,
  ChevronRight,
} from "lucide-react";
import { Button } from "../components/ui/button";
import { listingService } from "../services/listingService";
import type { Listing } from "../types/listing";
import { favoritesService } from "../services/favoritesService";
import { toast } from "sonner";
import { type ShellProps, useShellAuth } from "../lib/shellAuth";

export default function ListingDetails({
  shellProps,
}: {
  shellProps?: ShellProps;
}) {
  const { id } = useParams();
  const navigate = useNavigate();

  const [listing, setListing] = useState<Listing | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [carouselOpen, setCarouselOpen] = useState(false);
  const [currentImageIndex, setCurrentImageIndex] = useState(0);

  const [isSaved, setIsSaved] = useState(false);
  const { authSnapshot, isAuthenticated } = useShellAuth(shellProps);
  const isSold = Boolean(listing?.deletedAt);
  const currentUserId = authSnapshot?.userId;
  const isOwnListing = Boolean(
    listing &&
      currentUserId &&
      listing.sellerId &&
      currentUserId === listing.sellerId,
  );
  const isLoggedIn = isAuthenticated;

  useEffect(() => {
    if (!id) {
      setListing(null);
      setError("Listing not found.");
      setLoading(false);
      return;
    }

    let mounted = true;

    setLoading(true);
    setError(null);

    listingService
      .getListingById(id)
      .then((data) => {
        if (!mounted) return;
        setListing(data);
      })
      .catch((err: unknown) => {
        if (!mounted) return;
        setListing(null);
        setError(
          err instanceof Error ? err.message : "Failed to load listing.",
        );
      })
      .finally(() => {
        if (mounted) {
          setLoading(false);
        }
      });

    return () => {
      mounted = false;
    };
  }, [id]);

  useEffect(() => {
    if (!listing) return;

    if (!isLoggedIn) {
      setIsSaved(false);
      return;
    }

    favoritesService
      .isFavorite(listing.id)
      .then(setIsSaved)
      .catch(() => setIsSaved(false));
  }, [listing, isLoggedIn]);

  if (loading) {
    return (
      <main className="min-h-screen bg-background text-foreground px-6 py-10 flex items-center justify-center">
        <p className="text-lg text-muted-foreground animate-pulse">
          Loading...
        </p>
      </main>
    );
  }

  if (error || !listing) {
    return (
      <main className="min-h-screen bg-background text-foreground px-6 py-10 flex items-center justify-center">
        <p className="text-lg text-destructive">
          {error ?? "Listing not found."}
        </p>
      </main>
    );
  }

  const openCarousel = (index: number) => {
    setCurrentImageIndex(index);
    setCarouselOpen(true);
  };

  const nextImage = () => {
    setCurrentImageIndex((prev) => (prev + 1) % listing.images.length);
  };

  const prevImage = () => {
    setCurrentImageIndex(
      (prev) => (prev - 1 + listing.images.length) % listing.images.length,
    );
  };

  function handleViewShop(e: React.MouseEvent, sellerId: string) {
    e.stopPropagation();
    navigate(`/seller/${listing?.sellerId}`);
  }

  const thumbnails = listing.images.slice(1);
  const showOverlay = thumbnails.length > 3;
  const visibleThumbnails = showOverlay ? thumbnails.slice(0, 4) : thumbnails;

  const gridColsClass =
    visibleThumbnails.length === 1
      ? "grid-cols-1"
      : visibleThumbnails.length === 2
        ? "grid-cols-2"
        : visibleThumbnails.length === 3
          ? "grid-cols-3"
          : "grid-cols-4";

  return (
    <div className="min-h-screen bg-background text-foreground font-sans flex flex-col relative">
      {/* Main Content */}
      <main className="flex-1 max-w-6xl mx-auto w-full px-8 py-10 md:py-16">
        <div className="grid grid-cols-1 md:grid-cols-2 gap-12">
          {/* Left Column - Images */}
          <div className="space-y-4">
            <div
              className="aspect-[4/3] rounded-xl overflow-hidden bg-muted border border-border shadow-sm cursor-pointer"
              onClick={() => openCarousel(0)}
            >
              <img
                src={listing.images[0]}
                alt={listing.title}
                className="w-full h-full object-cover hover:scale-105 transition-transform duration-500"
              />
            </div>

            {visibleThumbnails.length > 0 && (
              <div className={`grid ${gridColsClass} gap-4`}>
                {visibleThumbnails.map((thumb, idx) => {
                  const isLastVisible = idx === 3;
                  const isOverlayActive = isLastVisible && showOverlay;
                  const actualImageIndex = idx + 1;

                  return (
                    <div
                      key={idx}
                      className={`relative aspect-square rounded-lg overflow-hidden bg-muted border border-border cursor-pointer ${idx === 0 ? "border-2 border-primary" : ""}`}
                      onClick={() => openCarousel(actualImageIndex)}
                    >
                      <img
                        src={thumb}
                        alt={`Thumbnail ${idx + 1}`}
                        className="w-full h-full object-cover"
                      />
                      {isOverlayActive && (
                        <div className="absolute inset-0 bg-black/40 flex items-center justify-center text-2xl font-bold text-white backdrop-blur-[2px] transition-all hover:bg-black/50 hover:backdrop-blur-sm">
                          +{thumbnails.length - 3}
                        </div>
                      )}
                    </div>
                  );
                })}
              </div>
            )}
          </div>

          {/* Right Column - Details */}
          <div className="flex flex-col">
            <p className="text-xs font-semibold tracking-wider text-muted-foreground mb-3">
              {listing.category}
            </p>
            <h1 className="text-4xl md:text-5xl font-serif font-bold text-foreground leading-tight mb-6">
              {listing.title}
            </h1>

            <div className="flex items-center gap-4 mb-8">
              <span className="text-4xl font-serif text-primary">
                ${listing.price}
              </span>
              <span className="px-3 py-1 bg-muted text-muted-foreground text-sm rounded-full font-medium">
                {listing.condition}
              </span>
            </div>

            <p className="text-base text-foreground leading-relaxed mb-8 whitespace-pre-line">
              {listing.description}
            </p>

            <div className="space-y-4 mb-10 text-sm">
              {isSold && (
                <div className="rounded-xl border border-amber-300 bg-amber-50 px-4 py-3 text-sm font-medium text-amber-900">
                  Item is sold.
                </div>
              )}
              <div className="flex justify-between items-center py-2 border-b border-border/50">
                <span className="text-muted-foreground">Location</span>
                <span className="font-medium text-foreground">
                  {listing.location}
                </span>
              </div>
              <div className="flex justify-between items-center py-2 border-b border-border/50">
                <span className="text-muted-foreground">Listed</span>
                <span className="font-medium text-foreground">
                  {new Date(listing.listedDate).toLocaleDateString("de-DE")}{" "}
                  {new Date(listing.listedDate).toLocaleTimeString("de-DE", {
                    hour: "2-digit",
                    minute: "2-digit",
                  })}
                </span>
              </div>
            </div>

            <div className="space-y-4 mb-10">
              <Button
                type="button"
                size="lg"
                className="w-full text-base h-12 bg-[#8C2323] hover:bg-[#701c1c] text-white border-transparent disabled:bg-muted disabled:text-muted-foreground cursor-pointer"
                disabled={isSold || isOwnListing}
                onClick={() => {
                  if (!listing) return;
                  if (isSold || isOwnListing) return;
                  if (!isLoggedIn) {
                    shellProps?.login?.();
                    return;
                  }
                  shellProps?.openChatWidget?.({ listingId: listing.id });
                }}
              >
                <MessageSquare className="w-5 h-5 mr-2" /> Message Seller
              </Button>
              <Button
                type="button"
                variant={isSaved ? "destructive" : "outline"}
                size="lg"
                className="w-full text-base h-12 text-primary hover:text-primary hover:bg-primary/5 border-primary/20 cursor-pointer"
                disabled={isSold || isOwnListing}
                onClick={async () => {
                  if (!listing) return;
                  if (isSold || isOwnListing) return;

                  if (!isLoggedIn) {
                    shellProps?.login?.();
                    return;
                  }

                  try {
                    const wasSaved = isSaved;
                    const nextSaved = await favoritesService.toggle(
                      listing.id,
                      wasSaved,
                    );
                    setIsSaved(nextSaved);

                    if (!wasSaved && nextSaved) {
                      toast.success(`Added ${listing.title} to favorites`, {
                        position: "bottom-right",
                      });
                    } else if (wasSaved && !nextSaved) {
                      toast.error(`Removed ${listing.title} from favorites`, {
                        position: "bottom-right",
                      });
                    } else {
                      toast.error("Failed to update favorites");
                    }
                  } catch {
                    toast.error("Failed to update favorites");
                  }
                }}
              >
                <Heart
                  className={`w-5 h-5 mr-2 ${isSaved ? "fill-current" : ""}`}
                />
                {isSold
                  ? "Item sold"
                  : isSaved
                    ? "Remove from favorites"
                    : "Add to favorites"}
              </Button>
            </div>

            {/* Seller Card */}
            <div className="p-4 rounded-xl border border-border bg-card flex items-center justify-between">
              <div className="flex items-center gap-4">
                <div className="w-12 h-12 rounded-full overflow-hidden border border-border">
                  <div className="h-12 w-12 rounded-full flex items-center justify-center text-lg font-semibold">
                    {listing.seller.first_name.charAt(0).toUpperCase()}
                  </div>
                </div>

                <div>
                  <h3 className="font-medium text-foreground">
                    {listing.seller.first_name} {listing.seller.last_name}
                  </h3>

                  <div className="flex items-center text-sm text-muted-foreground mt-0.5">
                    <Star className="w-4 h-4 text-primary fill-primary mr-1" />
                    <span>4.8</span>
                    <span className="ml-1">(42 reviews)</span>
                  </div>
                </div>
              </div>

              <button
                className="text-primary text-sm font-medium hover:underline cursor-pointer"
                onClick={(e) => handleViewShop(e, listing.seller.id)}
              >
                View Shop
              </button>
            </div>
          </div>
        </div>
      </main>

      {/* Carousel Modal */}
      {carouselOpen && (
        <div className="fixed inset-0 z-50 bg-background/90 backdrop-blur-md flex items-center justify-center p-4 md:p-12">
          <button
            onClick={() => setCarouselOpen(false)}
            className="absolute top-6 right-6 z-50 p-3 bg-card border border-border hover:bg-muted text-foreground rounded-full shadow-md transition-colors cursor-pointer"
          >
            <X className="w-6 h-6" />
          </button>

          <div className="relative w-full h-full flex flex-col items-center justify-center max-w-6xl">
            <button
              onClick={(e) => {
                e.stopPropagation();
                prevImage();
              }}
              className="absolute left-0 z-50 p-4 bg-card/80 hover:bg-card border border-border text-foreground rounded-full shadow-lg transition-colors backdrop-blur-sm -translate-x-2 md:-translate-x-6 cursor-pointer"
            >
              <ChevronLeft className="w-8 h-8" />
            </button>

            <img
              src={listing.images[currentImageIndex]}
              alt={`Gallery Image ${currentImageIndex + 1}`}
              className="max-w-full max-h-[85vh] object-contain drop-shadow-2xl rounded-lg"
            />

            <button
              onClick={(e) => {
                e.stopPropagation();
                nextImage();
              }}
              className="absolute right-0 z-50 p-4 bg-card/80 hover:bg-card border border-border text-foreground rounded-full shadow-lg transition-colors backdrop-blur-sm translate-x-2 md:translate-x-6 cursor-pointer"
            >
              <ChevronRight className="w-8 h-8" />
            </button>

            <div className="absolute bottom-0 left-1/2 -translate-x-1/2 translate-y-6 md:translate-y-10 px-5 py-2.5 bg-card border border-border rounded-full text-sm font-semibold shadow-md">
              {currentImageIndex + 1} / {listing.images.length}
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
