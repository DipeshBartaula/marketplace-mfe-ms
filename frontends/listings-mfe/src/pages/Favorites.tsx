import React, { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import { Trash2 } from "lucide-react";
import { Button, Card } from "../components/ui";
import { favoritesService } from "../services/favoritesService";
import { ListingPreview } from "../types/listing";
import { type ShellProps } from "../lib/shellAuth";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "../components/ui/alert-dialog";

export default function Favorites({ shellProps }: { shellProps?: ShellProps }) {
  const [favorites, setFavorites] = useState<ListingPreview[]>([]);
  const [loading, setLoading] = useState(true);
  const navigate = useNavigate();

  useEffect(() => {
    let mounted = true;
    favoritesService
      .getAll()
      .then((data) => {
        if (mounted) setFavorites(data);
      })
      .finally(() => {
        if (mounted) setLoading(false);
      });

    return () => {
      mounted = false;
    };
  }, []);

  return (
    <main className="min-h-screen bg-background text-foreground">
      <div className="mb-8 space-y-4 pb-6">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h1 className="text-3xl font-bold">My Favorites</h1>
            <p className="mt-2 text-sm text-muted-foreground">
              Saved listings are collected here so you can revisit them later.
            </p>
          </div>
          <Button variant="secondary" onClick={() => navigate("/")}>
            Browse Listings
          </Button>
        </div>
        <div className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
          <span>{favorites.length} saved items</span>
        </div>
      </div>

      {loading ? (
        <p>Loading saved favorites…</p>
      ) : favorites.length === 0 ? (
        <p>You have not saved any listings yet.</p>
      ) : (
        <div className="space-y-4">
          {favorites.map((listing) => (
            <Card
              key={listing.id}
              className="cursor-pointer rounded-3xl border border-border bg-card/80 hover:bg-card/90 hover:shadow-xl transition-all"
            >
              <div className="flex flex-col md:flex-row md:items-center gap-6 p-6">
                <div
                  className="flex flex-col md:flex-row md:items-center gap-6 flex-1"
                  onClick={() =>
                    navigate(`/listing/${listing.id}`, { replace: true })
                  }
                >
                  <div className="overflow-hidden rounded-3xl w-full md:w-40 h-32 bg-muted">
                    <img
                      src={listing.image}
                      alt={listing.title}
                      className="w-full h-full object-cover transition-transform duration-300 hover:scale-105"
                    />
                  </div>

                  <div className="min-w-0 flex-1">
                    <p className="text-xs font-semibold uppercase tracking-[0.2em] text-muted-foreground">
                      {listing.category}
                    </p>

                    <h2 className="truncate text-xl font-semibold text-foreground">
                      {listing.title}
                    </h2>

                    <p className="text-sm leading-6 text-muted-foreground">
                      {listing.material}
                    </p>

                    <p className="text-lg font-semibold text-foreground">
                      ${listing.price}
                    </p>
                  </div>
                </div>

                <div className="flex flex-col gap-2 self-center">
                  <AlertDialog>
                    <AlertDialogTrigger asChild>
                      <Button
                        variant="destructive"
                        size="sm"
                        className="w-full justify-center rounded-lg cursor-pointer"
                        onClick={(e) => e.stopPropagation()}
                      >
                        <Trash2 className="mr-2" /> Remove from favorites
                      </Button>
                    </AlertDialogTrigger>

                    <AlertDialogContent>
                      <AlertDialogHeader>
                        <AlertDialogTitle>
                          Remove from favorites?
                        </AlertDialogTitle>
                        <AlertDialogDescription>
                          This item will be removed from your favorites list.
                          You can always add it again later.
                        </AlertDialogDescription>
                      </AlertDialogHeader>

                      <AlertDialogFooter>
                        <AlertDialogCancel>Cancel</AlertDialogCancel>

                        <AlertDialogAction
                          onClick={async (e) => {
                            e.stopPropagation();
                            await favoritesService.remove(listing.id);
                            const nextFavorites =
                              await favoritesService.getAll();
                            setFavorites(nextFavorites);
                          }}
                        >
                          Remove
                        </AlertDialogAction>
                      </AlertDialogFooter>
                    </AlertDialogContent>
                  </AlertDialog>
                </div>
              </div>
            </Card>
          ))}
        </div>
      )}
    </main>
  );
}
