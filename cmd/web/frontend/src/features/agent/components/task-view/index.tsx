import { Button } from "@/components/ui/button";
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { Link } from "react-router-dom";
import { PanelMessage } from "@/components/ui/pannel-message";
import { Table, TableCell, TableHeadCell } from "@/components/ui/table";
import { loadTask, loadTasks } from "@/lib/agent-api";
import { displayTime } from "../../schedule";
import { TaskEditor } from "../task-editor";
import { TaskRuns } from "../task-runs";
import styles from "./index.module.css";

type Props = { projectID: number; base: string; taskId?: string };

export function TaskView({ projectID, base, taskId }: Props) {
  const { t } = useTranslation(undefined, { keyPrefix: "agentTasks" });
  const list = useQuery({
    queryKey: ["agentTasks", projectID],
    queryFn: ({ signal }) => loadTasks(projectID, signal),
    enabled: !taskId, retry: false, gcTime: 0,
  });
  const detail = useQuery({
    queryKey: ["agentTasks", projectID, taskId],
    queryFn: ({ signal }) => loadTask(projectID, Number(taskId), signal),
    enabled: !!taskId && taskId !== "new", retry: false, gcTime: 0,
    refetchOnWindowFocus: false,
  });
  const query = taskId ? detail : list;
  if (taskId !== "new") {
    if (query.isError && !query.data) return <div role="alert">
      <PanelMessage title={t("failed")} />
      <Button variant="secondary" onClick={() => void query.refetch()}>{t("retry")}</Button>
    </div>;
    if (query.isPending) return <PanelMessage title={t("loading")} />;
  }
  if (taskId) return <>
    <TaskEditor projectID={projectID} base={base} task={detail.data} />
    {detail.data && <TaskRuns task={detail.data} stale={detail.isError} />}
  </>;

  return <section className={styles.view}>
    <header><h2>{t("title")}</h2><Link to={base + "/new"}>{t("create")}</Link></header>
    {!list.data?.length ? <PanelMessage title={t("empty")} /> :
      <Table minWidth="720px">
        <thead><tr>{["name", "state", "schedule", "start", "next"].map(key =>
          <TableHeadCell key={key}>{t(key)}</TableHeadCell>)}</tr></thead>
        <tbody>{list.data.map(task => <tr key={task.id}>
          <TableCell><Link to={base + "/" + task.id}>{task.name}</Link></TableCell>
          <TableCell>{t(task.state)} · {t(task.enabled ? "enabled" : "disabled")}</TableCell>
          <TableCell>{task.repeat ? task.cron_formula : t("once")}</TableCell>
          <TableCell>{displayTime(task.started_at)}</TableCell>
          <TableCell>{displayTime(task.scheduled_at)}</TableCell>
        </tr>)}</tbody>
      </Table>}
  </section>;
}
