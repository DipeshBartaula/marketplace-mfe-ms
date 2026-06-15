import React, { useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Eye, Edit3, Trash2 } from 'lucide-react'
import { Button, Card, Pagination } from '../components/ui'
import { addEditService, MyListingItem } from '../services/addEditService'

const PAGE_SIZE = 4

export default function MyListings() {
  const [listings, setListings] = useState<MyListingItem[]>([])
  const [loading, setLoading] = useState(true)
  const [currentPage, setCurrentPage] = useState(1)
  const navigate = useNavigate()

  useEffect(() => {
    let mounted = true
    addEditService
      .getMyListings()
      .then((data) => {
        if (mounted) setListings(data)
      })
      .finally(() => mounted && setLoading(false))

    return () => {
      mounted = false
    }
  }, [])

  function handleView(e: React.MouseEvent, id: string) {
    e.stopPropagation()
    navigate(`/${id}`)
  }

  function handleEdit(e: React.MouseEvent, id: string) {
    e.stopPropagation()
    navigate(`/edit/${id}`)
  }

  async function handleDelete(e: React.MouseEvent, id: string) {
    e.stopPropagation()
    try {
      await addEditService.deleteListing(id)
      setListings((prev) => prev.filter((l) => l.id !== id))
    } catch (err) {
      console.error('Failed to delete listing:', err)
    }
  }

  const pageCount = Math.max(1, Math.ceil(listings.length / PAGE_SIZE))

  const currentItems = useMemo(() => {
    const start = (currentPage - 1) * PAGE_SIZE
    return listings.slice(start, start + PAGE_SIZE)
  }, [currentPage, listings])

  function handlePrevPage() {
    setCurrentPage((page) => Math.max(1, page - 1))
  }

  function handleNextPage() {
    setCurrentPage((page) => Math.min(pageCount, page + 1))
  }

  return (
    <main className="min-h-screen bg-background text-foreground">
      <div className="mb-8 space-y-4 pb-6">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h1 className="text-3xl font-bold">My Listings</h1>
            <p className="mt-2 text-sm text-muted-foreground">Manage your listings, see availability, and visit each item page.</p>
          </div>
          <Button variant="secondary" onClick={() => navigate('/add')}>
            Create a New Product
          </Button>
        </div>
        <div className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
          <span>{listings.length} total listings</span>
          <span className="text-muted-foreground">|</span>
          <span>{currentItems.length} shown on this page</span>
        </div>
      </div>

      {loading ? (
        <p>Loading your listings…</p>
      ) : listings.length === 0 ? (
        <p>You haven't posted any listings yet.</p>
      ) : (
        <>
          <div className="space-y-4">
            {currentItems.map((listing) => (
              <Card
                key={listing.id}
                className="cursor-pointer border border-border bg-background/90 hover:border-primary/50 hover:shadow-lg transition-all"
                onClick={() => navigate(`/${listing.id}`)}
              >
                <div className="flex flex-col gap-4 p-5 md:flex-row md:items-center md:gap-6">
                  <img
                    src={listing.images?.[0] ?? ''}
                    alt={listing.title}
                    className="h-28 w-full rounded-3xl object-cover md:h-32 md:w-40"
                  />

                  <div className="min-w-0 flex-1">
                    <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
                      <div className="min-w-0">
                        <p className="text-xs font-semibold uppercase tracking-[0.2em] text-muted-foreground">{listing.category}</p>
                        <h2 className="truncate text-xl font-semibold text-foreground">{listing.title}</h2>
                        <p className="mt-2 text-sm leading-6 text-muted-foreground">{listing.description}</p>
                      </div>
                      <span
                        className={
                          listing.status === 'sold'
                            ? 'inline-flex rounded-full bg-red-100 px-3 py-1 text-xs font-semibold uppercase tracking-[0.2em] text-red-800'
                            : 'inline-flex rounded-full bg-emerald-100 px-3 py-1 text-xs font-semibold uppercase tracking-[0.2em] text-emerald-800'
                        }
                      >
                        {listing.status === 'sold' ? 'Sold' : 'Available'}
                      </span>
                    </div>

                    <div className="mt-4 flex flex-wrap items-center gap-3 text-sm text-muted-foreground">
                      <span>{listing.location}</span>
                      <span>•</span>
                      <span>{listing.condition}</span>
                      <span>•</span>
                      <span>{listing.listedDate}</span>
                    </div>
                  </div>

                  <div className="flex flex-col gap-2 self-start md:self-stretch">
                    <Button variant="outline" size="sm" className="w-full justify-center" onClick={(e) => handleView(e, listing.id)}>
                      <Eye className="mr-2" /> View
                    </Button>
                    <Button variant="secondary" size="sm" className="w-full justify-center" onClick={(e) => handleEdit(e, listing.id)}>
                      <Edit3 className="mr-2" /> Edit
                    </Button>
                    <Button variant="destructive" size="sm" className="w-full justify-center" onClick={(e) => handleDelete(e, listing.id)}>
                      <Trash2 className="mr-2" /> Delete
                    </Button>
                  </div>
                </div>

                <div className="border-t border-border/70 px-5 py-3 text-sm text-muted-foreground">
                  <span className="font-semibold text-foreground">€{listing.price}</span> · Listed {listing.listedDate}
                </div>
              </Card>
            ))}
          </div>

          {pageCount > 1 && (
            <Pagination
              currentPage={currentPage}
              pageCount={pageCount}
              itemStart={Math.min((currentPage - 1) * PAGE_SIZE + 1, listings.length)}
              itemEnd={Math.min(currentPage * PAGE_SIZE, listings.length)}
              itemTotal={listings.length}
              onPageChange={setCurrentPage}
            />
          )}
        </>
      )}
    </main>
  )
}