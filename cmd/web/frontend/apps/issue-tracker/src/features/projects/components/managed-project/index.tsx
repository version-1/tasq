import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router-dom";
import { Badge } from "@tasq/ui/badge";
import { IconProxy } from "@tasq/ui/icon-proxy";
import { Button } from "@tasq/ui/button";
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

const phaseStyles = {
  ready: ["status-ready", "circle-check"],
  pending: ["status-muted", "history"],
  archived: ["status-muted", "inbox"],
  failed: ["status-failed", "circle-alert"],
  cloning: ["status-in-progress", "history"],
  syncing: ["status-in-progress", "history"],
  queued: ["status-review", "history"],
  deleting: ["status-blocked", "ban"],
  deletingQueued: ["status-blocked", "history"],
} as const;

export function ManagedProject({ project, refresh, showSettings = false }: {
  showSettings?: boolean;
  project: Project;
  refresh: (action: ManagedAction) => Promise<void>;
}) {
  const { t } = useTranslation();
  const [busy, setBusy] = useState(false);
  const [purgeRevision, setPurgeRevision] = useState<number>();
  const [error, setError] = useState("");
  const available = actions(project);
  const confirm = purgeRevision === project.revision && available.includes("purge");
  const status = phase(project);
  const [variant, icon] = phaseStyles[status];
  const canOpen = showSettings && project.status !== "archived" && project.status !== "deleting";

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
    <section className={styles.row} aria-label={project.name}>
      <div className={styles.identity}>
        <IconProxy name="folder" size={18} />
        <div>
          <div className={styles.name}>
            <strong>{project.name}</strong>
            {project.name !== project.key && <code>{project.key}</code>}
          </div>
          <small>{project.remote || project.location}</small>
        </div>
      </div>
      <span role="status">
        <Badge variant={variant} icon={<IconProxy name={icon} size={14} />}>
          {t(`managed.${status}`)}
        </Badge>
      </span>
      {(canOpen || available.length > 0) && (
        <div className={styles.actions}>
          {available.map(action => (
            <Button key={action} disabled={busy} size="compact" variant="secondary"
              className={action === "purge" ? styles.purge : undefined}
              onClick={() => action === "purge" ? setPurgeRevision(project.revision) : void run(action)}>
              {t(`managed.${action}`)}
            </Button>
          ))}
          {canOpen && (
            <Link className={styles.settings} to={`/projects/${encodeURIComponent(project.key)}/settings`}
              aria-label={t("managed.openSettings", { name: project.name })}
              title={t("managed.openSettings", { name: project.name })}>
              <IconProxy name="settings" />
            </Link>
          )}
        </div>
      )}
      {project.failureReason && <div role="alert">{project.failureReason}</div>}
      {error && !confirm && <div role="alert">{error}</div>}
      {confirm && <DeleteProjectDialog project={project} error={error} isDeleting={busy}
        onCancel={() => setPurgeRevision(undefined)} onConfirm={() => run("purge")} />}
    </section>
  );
}
