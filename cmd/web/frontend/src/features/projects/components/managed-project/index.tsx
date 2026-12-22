import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { DeleteProjectDialog } from "@/components/dialog/delete-project";
import { requestProjectAction, type ManagedAction } from "@/lib/api";
import type { Project } from "@/lib/types";
import styles from "./index.module.css";

function actions(p: Project): ManagedAction[] {
  if (!p.remote || p.claimed) return [];
  if (p.status === "archived") return p.operation ? [] : ["restore", "purge"];
  if (p.status === "failed") return ["retry", "archive"];
  if (p.status === "ready" && !p.operation) return ["sync", "archive"];
  return p.status === "pending" || p.status === "ready" ? ["archive"] : [];
}

function phase(p: Project) {
  if (p.operation === "sync") return p.claimed ? "syncing" : "queued";
  if (p.operation === "purge" && !p.claimed) return "deletingQueued";
  return p.status;
}

export function ManagedProject({ project, refresh }: {
  project: Project;
  refresh: (action: ManagedAction) => Promise<void>;
}) {
  const { t } = useTranslation();
  const [busy, setBusy] = useState(false);
  const [purgeRevision, setPurgeRevision] = useState<number>();
  const confirm = purgeRevision === project.revision && actions(project).includes("purge");
  const [error, setError] = useState("");

  async function run(action: ManagedAction) {
    if (action === "archive" && !window.confirm(t("managed.confirm"))) return;
    setBusy(true);
    setError("");
    try {
      await requestProjectAction(project, action);
      setPurgeRevision(undefined);
      await refresh(action);
    } catch (cause) {
      setError(String(cause));
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className={styles.row}>
      <div className={styles.identity}>
        <strong>{project.name} · {project.key}</strong>
        <small>{project.remote || project.location}</small>
      </div>
      <span role="status">{t(`managed.${phase(project)}`)}</span>
      {actions(project).map(action => (
        <Button key={action} disabled={busy} size="compact" variant="secondary"
          onClick={() => action === "purge" ? setPurgeRevision(project.revision) : void run(action)}>
          {t(`managed.${action}`)}
        </Button>
      ))}
      {project.failureReason && <div role="alert">{project.failureReason}</div>}
      {error && !confirm && <div role="alert">{error}</div>}
      {confirm && <DeleteProjectDialog project={project} error={error} isDeleting={busy}
        onCancel={() => setPurgeRevision(undefined)} onConfirm={() => run("purge")} />}
    </section>
  );
}
