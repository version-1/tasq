import type { ReactNode } from "react";
import { IconProxy, type IconProxyName } from "../icon-proxy";
import { ServiceSwitch, type ServiceSwitchProps } from "./service-switch";
import { Switch } from "../switch";
import type { NavigationItem, NavigationLink } from "../navigation";
import styles from "./index.module.css";

type SidebarProps = {
  Link: NavigationLink;
  brand: ReactNode;
  home: NavigationItem;
  navigationLabel: string;
  navigation: (NavigationItem & { icon?: IconProxyName })[];
  section?: {
    label: string;
    title: string;
    items: NavigationItem[];
  } & ({ addLabel: string; onAdd: () => void } | { addLabel?: never; onAdd?: never });
  serviceSwitch?: ServiceSwitchProps;
  settings?: NavigationItem;
  themeLabel: string;
  isDarkMode: boolean;
  onDarkModeChange: (isDark: boolean) => void;
  buildInfo?: { version: string; commit?: string | null };
};

export function Sidebar({
  Link, brand, home, navigationLabel, navigation, section, settings, serviceSwitch,
  themeLabel, isDarkMode, onDarkModeChange, buildInfo,
}: SidebarProps) {
  return (
    <aside className={styles.sidebar}>
      <Link
        className={styles.brand}
        to={home.href}
        aria-label={home.label}
      >
        {brand}
      </Link>

      <nav
        className={styles.primaryNavigation}
        aria-label={navigationLabel}
      >
        {navigation.map((item) => (
          <Link
            key={item.href}
            className={item.active ? `${styles.navItem} ${styles.active}` : styles.navItem}
            to={item.href}
          >
            {item.icon && <IconProxy name={item.icon} className={styles.navIcon} />}
            {item.label}
          </Link>
        ))}
      </nav>

      {section && (
        <section className={styles.projects} aria-label={section.label}>
          <div className={styles.sectionHeader}>
            <span>{section.title}</span>
            {section.onAdd && (
              <button
                className={styles.addProjectButton}
                type="button"
                aria-label={section.addLabel}
                title={section.addLabel}
                onClick={section.onAdd}
              >
                <IconProxy name="plus" size={15} />
              </button>
            )}
          </div>
          <div className={styles.projectList}>
            {section.items.map((item) => (
              <Link
                key={item.href}
                className={item.active ? `${styles.projectItem} ${styles.active}` : styles.projectItem}
                to={item.href}
              >
                {item.label}
              </Link>
            ))}
          </div>
        </section>
      )}

      {settings && (
        <Link className={styles.settingsLink} to={settings.href}>
          <IconProxy name="settings" className={styles.navIcon} />
          {settings.label}
        </Link>
      )}

      {serviceSwitch && <ServiceSwitch key={serviceSwitch.path} {...serviceSwitch} />}

      <label className={styles.themeSwitch}>
        <span>{themeLabel}</span>
        <Switch
          aria-label={themeLabel}
          checked={isDarkMode}
          onChange={onDarkModeChange}
        />
      </label>

      {buildInfo && (
        <small
          className={styles.version}
          title={buildInfo.commit ? `commit: ${buildInfo.commit}` : undefined}
        >
          {buildInfo.version}
        </small>
      )}
    </aside>
  );
}
