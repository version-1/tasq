import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { ContextMenuItem } from "@/components/ui/context-menu";
import { Switch } from "@/components/ui/switch";
import { Tooltip } from "@/components/ui/tooltip";
import type { AutoMergeState } from "@/lib/api";
import styles from "./index.module.css";

export function AutoMergeControl({ id, state, disabled, change, menu, url }: {
  id: number;
  state?: AutoMergeState | "offline";
  disabled: boolean;
  change: (action: "start" | "stop") => void;
  menu?: boolean;
  url?: string;
}) {
  const { t } = useTranslation();
  const active = state === "running" || state === "stopping";
  const pending = state === "pending";
  const stop = () => change("stop");

  if (menu) {
    if (active) return null;
    const reason = pending || state === "idle" || state === "unverified"
      ? undefined : t(`issues.autoMerge.${state ?? "loading"}`);
    return (
      <Tooltip content={reason}>
        {(descriptionId, anchor) => (
          <ContextMenuItem checked={pending} label={`Auto Merge #${id}`}
            disabled={disabled} disabledReasonId={descriptionId}
            onSelect={pending ? stop : () => change("start")}
            trailingIcon={anchor(<Switch decorative checked={pending} disabled={disabled || !!reason} />)}>
            Auto Merge
          </ContextMenuItem>
        )}
      </Tooltip>
    );
  }

  if (!active && !pending && state !== "unverified") return null;
  return (
    <div className={styles.control} aria-live="polite">
      <span>{t(`issues.autoMerge.${state}`)}</span>
      {state === "unverified" ? (
        <a href={url} target="_blank" rel="noopener noreferrer">{t("issues.autoMerge.open")}</a>
      ) : state !== "stopping" && (
        <Button size="compact" variant="secondary" disabled={disabled} onClick={stop}>
          {t(pending ? "issues.autoMerge.cancel" : "issues.autoMerge.stop")}
        </Button>
      )}
    </div>
  );
}
