import { useEffect, useState, type FormEvent } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { fetchSettings, saveSettings } from "@/lib/api";
import type { ResolvedSettings, SettingsResponseData } from "@/lib/types";
import styles from "./index.module.css";

type Field = keyof ResolvedSettings;
type Draft = Partial<Record<Field, string | null>>;
const globalOnly = ["managed_root", "branch_template", "retention_days"];
const multiline = ["prompt", "after_create", "before_run", "after_run", "before_remove"];

export function SettingsEditor({ projectID }: { projectID?: number }) {
  const { t } = useTranslation();
  const [settings, setSettings] = useState<SettingsResponseData>();
  const [draft, setDraft] = useState<Draft>({});
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState(false);

  useEffect(() => {
    let active = true;
    void fetchSettings(projectID).then(
      data => { if (active) setSettings(data); },
      cause => { if (active) setError(String(cause)); },
    );
    return () => { active = false; };
  }, [projectID]);

  function edit(key: Field, value: string | null) {
    setSaved(false);
    setDraft(current => ({ ...current, [key]: value }));
  }

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (!settings) return;
    const patch = Object.fromEntries(Object.entries(draft).map(([key, value]) => [
      key, value !== null && typeof settings.effective[key as Field] === "number" ? Number(value) : value,
    ]));
    setSaving(true);
    setError("");
    try {
      setSettings(await saveSettings(patch, projectID));
      setDraft({});
      setSaved(true);
    } catch (cause) {
      setError(String(cause));
    } finally {
      setSaving(false);
    }
  }

  if (!settings) return <p role={error ? "alert" : "status"}>{error || t("managed.loading")}</p>;
  const fields = Object.keys(settings.effective) as Field[];
  return (
    <form className={styles.panel} onSubmit={submit}>
      <h2>{t(projectID ? "managed.local" : "managed.global")}</h2>
      {fields.filter(key => !projectID || !globalOnly.includes(key)).map(key => {
        const effective = settings.effective[key];
        const override = key in draft ? draft[key] : settings.overrides[key];
        const label = t(`managed.${key}`);
        const props = {
          "aria-label": label, value: override ?? "", disabled: saving,
          placeholder: draft[key] === null ? t("managed.clear") : String(effective) || t("managed.unset"),
          onChange: (event: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => edit(key, event.target.value),
        };
        return (
          <div key={key} className={styles.field}>
            <strong>{label}</strong>
            <div>
              {multiline.includes(key) ? <textarea {...props} rows={3} /> :
                <input {...props} type={typeof effective === "number" ? "number" : "text"} required={override != null} />}
              <small>{t(settings.overrides[key] == null ? "managed.inherited" : "managed.overridden")} · {t("managed.effective")} {String(effective) || t("managed.unset")}</small>
            </div>
            <Button variant="secondary" size="compact" disabled={saving || override == null}
              aria-label={t("managed.clear") + " " + label} onClick={() => edit(key, null)}>
              {t("managed.clear")}
            </Button>
          </div>
        );
      })}
      {error && <span role="alert">{error}</span>}
      {saved && <span role="status">{t("managed.saved")}</span>}
      <Button type="submit" disabled={saving || !Object.keys(draft).length}>{t("managed.save")}</Button>
    </form>
  );
}
