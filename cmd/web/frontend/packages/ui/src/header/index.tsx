import type { ReactNode } from "react";
import { Plus } from "lucide-react";
import type { NavigationItem, NavigationLink } from "../navigation";
import styles from "./index.module.css";

type HeaderProps = {
  Link: NavigationLink;
  breadcrumb: ReactNode;
  utilities?: ReactNode;
  title: string;
  titleAction?: ReactNode;
  trailingAction?: ReactNode;
  create?: { label: string; onClick: () => void };
  viewsLabel: string;
  tabs: readonly NavigationItem[];
};

export function Header({
  Link, breadcrumb, utilities, title, titleAction, trailingAction, create, viewsLabel, tabs,
}: HeaderProps) {
  return (
    <header className={styles.header}>
      <div className={styles.utilityRow}>
        {breadcrumb}
        <div className={styles.globalActions}>{utilities}</div>
      </div>
      <div className={styles.titleRow}>
        <div className={styles.titleGroup}>
          <h1>{title}</h1>
          {titleAction}
        </div>
        {trailingAction}
        {create && (
          <div className={styles.createActions}>
            <button type="button" className={styles.createButton} onClick={create.onClick}>
              <Plus aria-hidden="true" size={17} strokeWidth={1.8} />
              {create.label}
            </button>
          </div>
        )}
      </div>
      {tabs.length > 0 && (
        <div className={styles.viewRow}>
          <nav className={styles.tabs} aria-label={viewsLabel}>
            {tabs.map((tab) => (
              <Link
                key={tab.href}
                className={tab.active ? `${styles.tab} ${styles.active}` : styles.tab}
                to={tab.href}
                aria-current={tab.active ? "page" : undefined}
              >
                {tab.label}
              </Link>
            ))}
          </nav>
        </div>
      )}
    </header>
  );
}
