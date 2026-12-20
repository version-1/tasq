import { Link } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { PriorityBadge } from "@/features/issues/components/priority-badge";
import { StatusBadge } from "@/features/issues/components/status-badge";
import type { IssueSummary } from "@/lib/types";
import styles from "./index.module.css";

export type Actions = {
  onStatusChange: (id: number, status: "ready") => Promise<void>;
  onResolveIssue: (id: number) => void;
};

export function Card({ issue, onStatusChange, onResolveIssue }: Actions & { issue: IssueSummary }) {
  const { t } = useTranslation();
  return (
    <div className={styles.card}>
      <div>
        <StatusBadge status={issue.status} />
        <PriorityBadge priority={issue.priority} />
      </div>
      <Link to={"/issues/" + issue.id} title={issue.title}>
        #{issue.id} {issue.title}
      </Link>
      <div>
        <span title={issue.projectKey}>{issue.projectKey}</span>
        {issue.status === "backlog" && (
          <Button size="compact" variant="secondary" onClick={() => void onStatusChange(issue.id, "ready")}>
            {t("statuses.ready")}
          </Button>
        )}
        {issue.status === "blocked" && (
          <Button size="compact" variant="secondary" onClick={() => onResolveIssue(issue.id)}>
            {t("issues.resolve.action")}
          </Button>
        )}
      </div>
    </div>
  );
}
