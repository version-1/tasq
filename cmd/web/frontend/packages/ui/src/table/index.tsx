import type { ComponentPropsWithoutRef, ReactNode } from "react";
import styles from "./index.module.css";

type TableProps = ComponentPropsWithoutRef<"table"> & {
  minWidth?: string;
};

export function Table({ children, className, minWidth = "920px", style, ...props }: TableProps) {
  return (
    <div className={styles.tableWrap}>
      <table
        className={[styles.table, className].filter(Boolean).join(" ")}
        style={{ ...style, minInlineSize: minWidth }}
        {...props}
      >
        {children}
      </table>
    </div>
  );
}

export function TableHeader({ children }: { children: ReactNode }) {
  return <thead>{children}</thead>;
}

export function TableBody({ children }: { children: ReactNode }) {
  return <tbody>{children}</tbody>;
}

export function TableRow(props: ComponentPropsWithoutRef<"tr">) {
  return <tr {...props} />;
}

export function TableHeadCell({ className, ...props }: ComponentPropsWithoutRef<"th">) {
  return <th className={[styles.headCell, className].filter(Boolean).join(" ")} {...props} />;
}

export function TableCell({ className, ...props }: ComponentPropsWithoutRef<"td">) {
  return <td className={[styles.cell, className].filter(Boolean).join(" ")} {...props} />;
}
