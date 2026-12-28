import type { VariantProps } from "class-variance-authority";
import { cva } from "class-variance-authority";

export { default as Button } from "./Button.vue";

export const buttonVariants = cva(
  "inline-flex shrink-0 items-center justify-center gap-1 rounded-md text-sm font-medium whitespace-nowrap transition-[color,background-color,border-color] disabled:pointer-events-none disabled:bg-secondary disabled:text-disabled aria-invalid:border-destructive [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
  {
    variants: {
      variant: {
        default:
          "bg-primary text-primary-foreground hover:bg-primary/95 active:bg-muted-foreground",
        destructive: "bg-destructive text-destructive-foreground hover:bg-destructive/90",
        outline:
          "border bg-background text-muted-foreground hover:border-border-high hover:bg-accent hover:text-accent-foreground active:bg-pressed",
        secondary: "border bg-background text-muted-foreground hover:bg-accent",
        ghost:
          "text-muted-foreground hover:bg-accent hover:text-accent-foreground active:bg-pressed",
        link: "text-link underline-offset-4 hover:underline",
      },
      size: {
        default: "h-7 px-[7px]",
        xs: "h-6 rounded-sm px-[5px] text-xs",
        sm: "h-6 rounded-sm px-[5px] text-xs",
        lg: "h-8 rounded-lg px-3",
        icon: "size-7",
        "icon-xs": "size-6 rounded-sm",
        "icon-sm": "size-7",
        "icon-lg": "size-8 rounded-lg",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  },
);
export type ButtonVariants = VariantProps<typeof buttonVariants>;
