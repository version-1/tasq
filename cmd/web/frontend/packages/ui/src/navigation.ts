import type { ComponentType, ReactNode } from "react";

export type NavigationLink = ComponentType<{
  to: string;
  className: string;
  children: ReactNode;
  "aria-label"?: string;
  "aria-current"?: "page";
}>;

export type NavigationItem = {
  label: string;
  href: string;
  active?: boolean;
};
