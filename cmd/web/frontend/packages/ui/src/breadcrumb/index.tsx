import type { NavigationLink } from "../navigation";
import styles from "./index.module.css";

export type BreadcrumbSegment = { label: string; href?: string };

export function Breadcrumb({ Link, label, items }: {
  Link: NavigationLink;
  label: string;
  items: readonly BreadcrumbSegment[];
}) {
  return (
    <nav className={styles.breadcrumb} aria-label={label}>
      <ol className={styles.list}>
        {items.map((segment, index) => {
          const isLast = index === items.length - 1;

          return (
            <li className={styles.item} key={`${segment.label}-${index}`}>
              {index > 0 ? (
                <span className={styles.separator} aria-hidden="true">
                  &rsaquo;
                </span>
              ) : null}
              {segment.href && !isLast ? (
                <Link className={styles.link} to={segment.href}>
                  {segment.label}
                </Link>
              ) : (
                <span className={styles.current} aria-current={isLast ? "page" : undefined}>
                  {segment.label}
                </span>
              )}
            </li>
          );
        })}
      </ol>
    </nav>
  );
}
