import { useState, type FormEvent } from "react";
import { useTranslation } from "react-i18next";
import { createProject } from "@/lib/api";
import { toast } from "@/lib/toast";
import type { Project } from "@/lib/types";
import styles from "./index.module.css";

function repository(remote: string) {
  return remote.trim().replace(/^(https?:\/\/|ssh:\/\/)?([^@/]+@)?/, "").replace(":", "/").replace(/(\.git)?\/?$/, "");
}

export function AddProjectDialog({ onCancel, onCreated, projects = [] }: {
  onCancel: () => void;
  onCreated?: () => Promise<void>;
  projects?: Project[];
}) {
  const { t } = useTranslation();
  const [remote, setRemote] = useState("");
  const [key, setKey] = useState<string>();
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const slug = key ?? repository(remote).split("/").pop()?.toLowerCase().replace(/[^a-z0-9-]/g, "-") ?? "";
  const duplicate = projects.find(p => p.remote && repository(p.remote) === repository(remote));

  async function register(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    setSaving(true);
    setError("");
    try {
      await createProject({
        remote: remote.trim(), key: slug.trim(),
        name: String(data.get("name")).trim() || slug.trim(),
        description: String(data.get("description")).trim(),
      }, { silent: true });
      await onCreated?.();
      onCancel();
      toast.success({ message: t("managed.registered") });
    } catch (cause) {
      setError(String(cause));
      setSaving(false);
    }
  }

  return (
    <div className={styles.dialogBackdrop} role="presentation">
      <section aria-labelledby="add-project-title" aria-modal="true" className={styles.dialog} role="dialog">
        <form className={styles.dialogContent} onSubmit={register}>
          <div className={styles.dialogHeader}>
            <h2 id="add-project-title">{t("addProject.title")}</h2>
            <button type="button" disabled={saving} aria-label={t("addProject.close")} onClick={onCancel}>×</button>
          </div>
          <label>{t("managed.remote")}<input required value={remote} onChange={e => setRemote(e.target.value)} /></label>
          {duplicate && <span role="alert">{t("managed.duplicate", { key: duplicate.key })}</span>}
          <label>{t("addProject.fields.key")}<input required value={slug} onChange={e => setKey(e.target.value)} /></label>
          <label>{t("addProject.fields.name")}<input name="name" placeholder={slug} /></label>
          <label>{t("addProject.fields.description")}<input name="description" /></label>
          {error && <span role="alert">{error}</span>}
          <div className={styles.dialogActions}>
            <button type="button" disabled={saving} onClick={onCancel}>{t("addProject.cancel")}</button>
            <button type="submit" disabled={saving}>{t(saving ? "addProject.saving" : "addProject.submit")}</button>
          </div>
        </form>
      </section>
    </div>
  );
}
