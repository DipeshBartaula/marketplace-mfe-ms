import React, { useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import { Eye, Edit3, Trash2 } from "lucide-react";
import { Button, Card, Pagination } from "../components/ui";
import { RequireSignIn } from "../components/auth/RequireSignIn";
import { type ShellProps, useShellAuth } from "../lib/shellAuth";
import { listingService } from "../services/listingService";
import type { Listing } from "../types/listing";
import {
  AlertDialog,
  AlertDialogTrigger,
  AlertDialogContent,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogCancel,
  AlertDialogAction,
} from "../components/ui/alert-dialog";

type MyListing = Listing & { status: "available" | "sold" };

const PAGE_SIZE = 4;

export default function MyListings({
  shellProps,
}: {
  shellProps?: ShellProps;
}) {
  const [listings, setListings] = useState<MyListing[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const [currentPage, setCurrentPage] = useState(1);
  const navigate = useNavigate();
  const { isAuthenticated, isAuthLoading } = useShellAuth(shellProps);

  useEffect(() => {
    if (isAuthLoading) return;
    if (!isAuthenticated) {
      setLoading(false);
      setListings([]);
      return;
    }

    let mounted = true;
    setLoading(true);
    setError(null);
    listingService
      .getMyListings()
      .then((data) => {
        if (mounted) setListings(data);
      })
      .catch((err: unknown) => {
        if (mounted) {
          setError(
            err instanceof Error
              ? err.message
              : "Failed to load your listings.",
          );
        }
      })
      .finally(() => mounted && setLoading(false));

    return () => {
      mounted = false;
    };
  }, [isAuthenticated, isAuthLoading]);

  function handleView(e: React.MouseEvent, id: string) {
    e.stopPropagation();
    navigate(`/listing/${id}`);
  }

  function handleEdit(e: React.MouseEvent, id: string) {
    e.stopPropagation();
    navigate(`/edit/${id}`);
  }

  async function handleDelete(e: React.MouseEvent, id: string) {
    e.stopPropagation();
    setDeletingId(id);

    try {
      await listingService.deleteListing(id);

      setListings((prev) =>
        prev.map((l) => (l.id === id ? { ...l, status: "sold" } : l)),
      );
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Failed to update listing.",
      );
    } finally {
      setDeletingId(null);
    }
  }

  const pageCount = Math.max(1, Math.ceil(listings.length / PAGE_SIZE));

  const currentItems = useMemo(() => {
    const start = (currentPage - 1) * PAGE_SIZE;
    return listings.slice(start, start + PAGE_SIZE);
  }, [currentPage, listings]);

  function handlePrevPage() {
    setCurrentPage((page) => Math.max(1, page - 1));
  }

  function handleNextPage() {
    setCurrentPage((page) => Math.min(pageCount, page + 1));
  }

  if (isAuthLoading || loading) {
    return (
      <main className="min-h-screen bg-background text-foreground flex items-center justify-center">
        <p>Loading your listings…</p>
      </main>
    );
  }

  if (!isAuthenticated) {
    return (
      <RequireSignIn
        shellProps={shellProps}
        title="Sign in to manage your listings"
        description="Your listings are tied to your account, so we need an authenticated session before we can load them."
      />
    );
  }

  return (
    <main className="min-h-screen bg-background text-foreground">
      <div className="mb-8 space-y-4 pb-6">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h1 className="text-3xl font-bold">My Listings</h1>
            <p className="mt-2 text-sm text-muted-foreground">
              Manage your listings, see availability, and visit each item page.
            </p>
          </div>
          <Button variant="secondary" onClick={() => navigate("/add")}>
            Create a New Product
          </Button>
        </div>
        <div className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
          <span>{listings.length} total listings</span>
          <span className="text-muted-foreground">|</span>
          <span>{currentItems.length} shown on this page</span>
        </div>
      </div>

      {error ? (
        <p className="text-destructive">{error}</p>
      ) : listings.length === 0 ? (
        <p>You haven't posted any listings yet.</p>
      ) : (
        <>
          <div className="space-y-4">
            {currentItems.map((listing) => (
              <Card
                key={listing.id}
                className="cursor-pointer border border-border bg-background/90 hover:border-primary/50 hover:shadow-lg transition-all"
                onClick={() => navigate(`/listing/${listing.id}`)}
              >
                <div className="flex flex-col gap-4 p-5 md:flex-row md:items-center md:gap-6">
                  <img
                    src={listing.images?.[0] ?? ""}
                    alt={listing.title}
                    className="h-28 w-full rounded-3xl object-cover md:h-32 md:w-40"
                  />

                  <div className="min-w-0 flex-1">
                    <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
                      <div className="min-w-0">
                        <p className="text-xs font-semibold uppercase tracking-[0.2em] text-muted-foreground">
                          {listing.category}
                        </p>
                        <h2 className="truncate text-xl font-semibold text-foreground">
                          {listing.title}
                        </h2>
                        <p className="mt-2 text-sm leading-6 text-muted-foreground">
                          {listing.description}
                        </p>
                      </div>
                      <span
                        className={
                          listing.status === "sold"
                            ? "inline-flex rounded-full bg-red-100 px-3 py-1 text-xs font-semibold uppercase tracking-[0.2em] text-red-800 w-max"
                            : "inline-flex rounded-full bg-emerald-100 px-3 py-1 text-xs font-semibold uppercase tracking-[0.2em] text-emerald-800 w-max"
                        }
                      >
                        {listing.status === "sold" ? "Sold" : "Available"}
                      </span>
                    </div>

                    <div className="mt-4 flex flex-wrap items-center gap-3 text-sm text-muted-foreground">
                      <span>{listing.location}</span>
                      <span>•</span>
                      <span>{listing.condition}</span>
                    </div>
                  </div>

                  <div className="flex flex-col gap-2 self-start md:self-stretch">
                    <Button
                      variant="outline"
                      size="sm"
                      className="w-full justify-center"
                      onClick={(e) => handleView(e, listing.id)}
                    >
                      <Eye className="mr-2" /> View
                    </Button>
                    <Button
                      variant="secondary"
                      size="sm"
                      className="w-full justify-center"
                      disabled={listing.status === "sold"}
                      onClick={(e) => {
                        e.stopPropagation();
                        if (listing.status !== "sold")
                          handleEdit(e, listing.id);
                      }}
                    >
                      <Edit3 className="mr-2" />
                      Edit
                    </Button>

                    <AlertDialog>
                      <AlertDialogTrigger asChild>
                        <Button
                          variant="destructive"
                          size="sm"
                          className="w-full justify-center"
                          disabled={
                            deletingId === listing.id ||
                            listing.status === "sold"
                          }
                          onClick={(e) => e.stopPropagation()}
                        >
                          <Trash2 className="mr-2" />
                          {listing.status === "sold" ? "Sold" : "Mark as Sold"}
                        </Button>
                      </AlertDialogTrigger>

                      <AlertDialogContent onClick={(e) => e.stopPropagation()}>
                        <AlertDialogHeader>
                          <AlertDialogTitle>
                            {listing.status === "sold"
                              ? "Already Sold"
                              : "Mark this listing as Sold?"}
                          </AlertDialogTitle>

                          <AlertDialogDescription>
                            {listing.status === "sold"
                              ? "This listing is already marked as sold and cannot be deleted again."
                              : "This action will mark your listing as sold. It will remain visible but unavailable for purchase."}
                          </AlertDialogDescription>
                        </AlertDialogHeader>

                        <AlertDialogFooter>
                          <AlertDialogCancel>Cancel</AlertDialogCancel>

                          {listing.status !== "sold" && (
                            <AlertDialogAction
                              className="bg-red-600 hover:bg-red-700"
                              onClick={(e) => handleDelete(e, listing.id)}
                            >
                              Mark as Sold
                            </AlertDialogAction>
                          )}
                        </AlertDialogFooter>
                      </AlertDialogContent>
                    </AlertDialog>
                  </div>
                </div>

                <div className="border-t border-border/70 px-5 py-3 text-sm text-muted-foreground">
                  <span className="font-semibold text-foreground">
                    €{listing.price}
                  </span>{" "}
                  · Listed{" "}
                  {new Date(listing.listedDate).toLocaleDateString("de-DE")}{" "}
                  {new Date(listing.listedDate).toLocaleTimeString("de-DE", {
                    hour: "2-digit",
                    minute: "2-digit",
                  })}
                </div>
              </Card>
            ))}
          </div>

          {pageCount > 1 && (
            <Pagination
              currentPage={currentPage}
              pageCount={pageCount}
              itemStart={Math.min(
                (currentPage - 1) * PAGE_SIZE + 1,
                listings.length,
              )}
              itemEnd={Math.min(currentPage * PAGE_SIZE, listings.length)}
              itemTotal={listings.length}
              onPageChange={setCurrentPage}
            />
          )}
        </>
      )}
    </main>
  );
}
