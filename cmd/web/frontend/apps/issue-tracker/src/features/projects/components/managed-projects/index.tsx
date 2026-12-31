import { useTranslation } from "react-i18next";
import { Button } from "@tasq/ui/button";
import { IconProxy } from "@tasq/ui/icon-proxy";
import type { ManagedAction } from "@/lib/api";
import type { Project } from "@/lib/types";
import { ManagedProject } from "../managed-project";
import styles from "./index.module.css";

export function ManagedProjects({ projects, refresh, onAddProject }: {
  projects: readonly Project[];
  refresh: (action: ManagedAction) => Promise<void>;
  onAddProject: () => void;
}) {
  const { t } = useTranslation();
  return (
    <section className={styles.panel}>
      <div className={styles.toolbar}>
        <h2>{t("managed.title")} <span>{projects.length}</span></h2>
        <Button size="compact" onClick={onAddProject}>
          <IconProxy name="plus" />{t("sidebar.addProject")}
        </Button>
      </div>
      {projects.length === 0 ? <p className={styles.empty}>{t("managed.empty")}</p> : (
        <ul className={styles.list}>
          {projects.map(project => (
            <li key={project.id}>
              <ManagedProject project={project} refresh={refresh} showSettings />
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
