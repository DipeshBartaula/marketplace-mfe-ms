import React, { useEffect, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { ArrowLeft, Eye, Star } from "lucide-react";
import { Button, Card } from "../components/ui";
import { sellerService } from "../services/sellerService";
import { ListingPreview, Seller } from "../types/listing";
import { ShellProps } from "../lib/shellAuth";

export default function SellerProfile({
  shellProps,
}: {
  shellProps?: ShellProps;
}) {
  const { sellerId } = useParams();
  const [seller, setSeller] = useState<Seller | null>(null);
  const [listings, setListings] = useState<ListingPreview[]>([]);
  const [loading, setLoading] = useState(true);
  const navigate = useNavigate();

  useEffect(() => {
    if (!sellerId) return;
    let mounted = true;

    Promise.all([
      sellerService.getSellerProfile(sellerId),
      sellerService.getSellerListings(sellerId),
    ])
      .then(([profile, sellerListings]) => {
        if (mounted) {
          setSeller(profile);
          setListings(sellerListings);
        }
      })
      .finally(() => mounted && setLoading(false));

    return () => {
      mounted = false;
    };
  }, [sellerId]);

  if (loading) {
    return (
      <main className="min-h-screen bg-background text-foreground px-6 py-10 flex items-center justify-center">
        <p className="text-lg text-muted-foreground animate-pulse">
          Loading seller shop…
        </p>
      </main>
    );
  }

  if (!seller) {
    return (
      <main className="min-h-screen bg-background text-foreground px-6 py-10 flex items-center justify-center">
        <p className="text-lg text-destructive">Seller not found.</p>
      </main>
    );
  }

  const fullName = `${seller.first_name} ${seller.last_name}`;

  return (
    <main className="min-h-screen bg-background text-foreground">
      <div className="mb-8 space-y-6 pb-6">
        <div className="flex flex-col gap-8 sm:flex-row sm:items-center sm:justify-between px-2">
          <div className="flex items-center gap-6">
            <button
              type="button"
              className="text-muted-foreground hover:text-foreground flex items-center gap-2"
              onClick={() => navigate(-1)}
            >
              <ArrowLeft className="w-4 h-4" /> Back
            </button>

            <div className="flex items-center gap-4">
              <div className="w-20 h-20 rounded-full overflow-hidden border border-border bg-muted">
                <div className="w-full h-full flex items-center justify-center text-2xl font-semibold">
                  {seller.first_name.charAt(0).toUpperCase()}
                </div>
              </div>

              <div>
                <h1 className="text-3xl font-bold">{fullName}</h1>

                <div className="mt-2 text-sm text-muted-foreground space-y-1">
                  <p>{seller.email}</p>
                  {seller.phone && <p>{seller.phone}</p>}
                </div>
              </div>
            </div>
          </div>

          <div className="grid grid-cols-3 gap-4">
            <div className="rounded-xl bg-card/50 px-4 py-3">
              <p className="text-xl font-semibold text-foreground">
                {seller.rating?.toFixed(1)} <Star className="w-4 h-4 inline-block text-yellow-400" />
              </p>
              <p className="text-xs text-muted-foreground uppercase tracking-wide">
                Rating
              </p>
            </div>

            <div className="rounded-xl bg-card/50 px-4 py-3">
              <p className="text-xl font-semibold text-foreground">
                {seller.reviewsCount}
              </p>
              <p className="text-xs text-muted-foreground uppercase tracking-wide">
                Reviews
              </p>
            </div>

            <div className="rounded-xl bg-card/50 px-4 py-3">
              <p className="text-xl font-semibold text-foreground">
                {seller.followers}
              </p>
              <p className="text-xs text-muted-foreground uppercase tracking-wide">
                Followers
              </p>
            </div>
          </div>
        </div>

        <div className="grid gap-4 sm:grid-cols-3">
          <div className="rounded-3xl border border-border bg-card p-5">
            <p className="text-sm uppercase tracking-[0.2em] text-muted-foreground">
              Location
            </p>
            <p className="mt-2 text-base font-semibold text-foreground">
              {seller.location}
            </p>
          </div>

          <div className="rounded-3xl border border-border bg-card p-5">
            <p className="text-sm uppercase tracking-[0.2em] text-muted-foreground">
              Member since
            </p>
            <p className="mt-2 text-base font-semibold text-foreground">
              {seller.since}
            </p>
          </div>

          <div className="rounded-3xl border border-border bg-card p-5">
            <p className="text-sm uppercase tracking-[0.2em] text-muted-foreground">
              Total listings
            </p>
            <p className="mt-2 text-base font-semibold text-foreground">
              {listings.length}
            </p>
          </div>
        </div>
      </div>

      <section className="space-y-6">
        <div className="flex items-center justify-between gap-4">
          <div>
            <h2 className="text-2xl font-semibold">Shop by {fullName}</h2>
            <p className="mt-1 text-sm text-muted-foreground">
              Browse the seller’s current collection.
            </p>
          </div>

          <Button variant="outline" size="sm" onClick={() => navigate("/")} className="cursor-pointer">
            Browse Listings
          </Button>
        </div>

        {listings.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            No active listings are available for this seller yet.
          </p>
        ) : (
          <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
            {listings.map((listing) => (
              <Card
                key={listing.id}
                className="cursor-pointer border border-border bg-background/90 hover:border-primary/50 hover:shadow-lg transition-all"
                onClick={() => navigate(`/${listing.id}`)}
              >
                <div className="overflow-hidden bg-muted">
                  <img
                    src={listing.image}
                    alt={listing.title}
                    className="h-52 w-full object-cover"
                  />
                </div>

                <div className="p-5">
                  <p className="text-xs font-semibold uppercase tracking-[0.2em] text-muted-foreground">
                    {listing.category}
                  </p>

                  <h3 className="mt-2 text-xl font-semibold text-foreground truncate">
                    {listing.title}
                  </h3>

                  <p className="mt-3 text-sm leading-6 text-muted-foreground">
                    {listing.material}
                  </p>

                  <div className="mt-5 flex items-center justify-between gap-4">
                    <span className="text-lg font-semibold text-foreground">
                      ${listing.price}
                    </span>

                    {listing.status === "sold" ? (
                      <span className="text-sm font-medium text-destructive">
                        Sold Out
                      </span>
                    ) : (
                      <Button variant="ghost" size="sm" className="gap-2">
                        <Eye className="w-4 h-4" /> Browse
                      </Button>
                    )}
                  </div>
                </div>
              </Card>
            ))}
          </div>
        )}
      </section>
    </main>
  );
}
