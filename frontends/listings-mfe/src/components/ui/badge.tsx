import * as React from "react"
import { cva, type VariantProps } from "class-variance-authority"
import { cn } from "../../lib/utils"

const badgeVariants = cva(
  "inline-flex items-center rounded-full px-2.5 py-1 text-[10px] font-semibold uppercase tracking-[0.18em] shadow-sm",
  {
    variants: {
      variant: {
        default: "bg-primary text-on-primary",
        secondary: "bg-muted text-muted-foreground",
        outline: "border border-border bg-background text-foreground",
      },
      size: {
        default: "h-7",
        sm: "h-6 px-2 text-[9px]",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  },
)

const Badge = React.forwardRef<
  HTMLSpanElement,
  React.HTMLAttributes<HTMLSpanElement> & VariantProps<typeof badgeVariants>
>(({ className, variant, size, ...props }, ref) => (
  <span ref={ref} className={cn(badgeVariants({ variant, size, className }))} {...props} />
))
Badge.displayName = "Badge"

export { Badge, badgeVariants }
