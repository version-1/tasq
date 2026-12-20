import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import type { AutoMergeState } from "@/lib/api";
import styles from "./index.module.css";

export function AutoMergeControl({ id, state, disabled, change }: {
  id: number;
  state?: AutoMergeState | "offline";
  disabled: boolean;
  change: (action: "start" | "stop") => void;
}) {
  const { t } = useTranslation();
  const active = state === "running" || state === "stopping";
  const available = state === "idle" || state === "unverified";
  return (
    <div className={styles.control} aria-live="polite">
      {active ? (
        <>
          <span>{t(`issues.autoMerge.${state}`)}</span>
          <Button size="compact" variant="secondary" disabled={disabled || state === "stopping"}
            onClick={() => change("stop")}>{t("issues.autoMerge.stop")}</Button>
        </>
      ) : (
        <>
          <span>Auto Merge</span>
          <Switch aria-label={`Auto Merge #${id}`} checked={state === "pending"}
            disabled={disabled || !available} onChange={() => change("start")} />
          {state && state !== "idle" ? <span>{t(`issues.autoMerge.${state}`)}</span> : null}
        </>
      )}
    </div>
  );
}
