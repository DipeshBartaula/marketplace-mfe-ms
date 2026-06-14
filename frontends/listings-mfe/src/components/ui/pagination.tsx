import * as React from "react"
import { ChevronLeft, ChevronRight } from "lucide-react"
import { Button } from "./button"

interface PaginationProps {
  currentPage: number
  pageCount: number
  onPageChange: (page: number) => void
  itemStart: number
  itemEnd: number
  itemTotal: number
}

export function Pagination({ currentPage, pageCount, onPageChange, itemStart, itemEnd, itemTotal }: PaginationProps) {
  return (
    <div className="mt-6 flex flex-col gap-3 rounded-3xl border border-border bg-background p-4 shadow-sm sm:flex-row sm:items-center sm:justify-between">
      <p className="text-sm text-muted-foreground">
        Showing {itemStart}–{itemEnd} of {itemTotal} listings
      </p>

      <div className="inline-flex items-center gap-2 rounded-full border border-border bg-background p-1">
        <Button
          variant="outline"
          size="sm"
          className="px-3"
          onClick={() => onPageChange(Math.max(1, currentPage - 1))}
          disabled={currentPage === 1}
        >
          <ChevronLeft />
        </Button>

        <span className="px-3 text-sm text-foreground">
          Page {currentPage} of {pageCount}
        </span>

        <Button
          variant="outline"
          size="sm"
          className="px-3"
          onClick={() => onPageChange(Math.min(pageCount, currentPage + 1))}
          disabled={currentPage === pageCount}
        >
          <ChevronRight />
        </Button>
      </div>
    </div>
  )
}
