"use client";

import * as React from "react";
import {
  CircleCheckIcon,
  InfoIcon,
  Loader2Icon,
  OctagonXIcon,
  TriangleAlertIcon,
} from "lucide-react";
import { Toaster as Sonner, type ToasterProps } from "sonner";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "../../lib/utils";

const toasterVariants = cva("toaster group", {
  variants: {
    variant: {
      default: "",
      subtle: "opacity-90",
      elevated: "shadow-lg",
    },
    size: {
      default: "",
      sm: "scale-[0.92]",
      lg: "scale-[1.05]",
    },
  },
  defaultVariants: {
    variant: "default",
    size: "default",
  },
});

export interface AppToasterProps
  extends ToasterProps, VariantProps<typeof toasterVariants> {
  theme?: "light" | "dark" | "system";
}

const Toaster = React.forwardRef<HTMLDivElement, AppToasterProps>(
  ({ className, variant, size, theme = "system", ...props }, ref) => {
    return (
      <Sonner
        ref={ref}
        theme={theme}
        className={cn(toasterVariants({ variant, size }), className)}
        icons={{
          success: <CircleCheckIcon className="size-4" />,
          info: <InfoIcon className="size-4" />,
          warning: <TriangleAlertIcon className="size-4" />,
          error: <OctagonXIcon className="size-4" />,
          loading: <Loader2Icon className="size-4 animate-spin" />,
        }}
        style={
          {
            "--normal-bg": "var(--popover)",
            "--normal-text": "var(--popover-foreground)",
            "--normal-border": "var(--border)",
            "--border-radius": "var(--radius)",
          } as React.CSSProperties
        }
        toastOptions={{
          classNames: {
            toast: "cn-toast",
          },
        }}
        {...props}
      />
    );
  },
);

Toaster.displayName = "Toaster";

export { Toaster };
