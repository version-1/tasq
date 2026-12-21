import { useState, type FormEvent } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { Link, useNavigate } from "react-router-dom";
import { Button } from "@/components/ui/button";
import { removeTask, saveTask, TaskError } from "@/lib/agent-api";
import type { AgentTask, ReplaceTask } from "@/lib/types";
import { displayTime, localInput, validCron } from "../../schedule";
import styles from "./index.module.css";

type Props = { projectID: number; base: string; task?: AgentTask };

export function TaskEditor({ projectID, base, task }: Props) {
  const { t } = useTranslation(undefined, { keyPrefix: "agentTasks" });
  const [repeat, setRepeat] = useState(task?.repeat ?? false);
  const [now, setNow] = useState(!task);
  const [validation, setValidation] = useState("");
  const navigate = useNavigate();
  const client = useQueryClient();
  const change = useMutation({
    mutationFn: async (fields: ReplaceTask | "delete") => {
      if (fields === "delete") {
        if (task) await removeTask(projectID, task.id);
      } else {
        await saveTask(projectID, task?.id, fields);
      }
    },
    onSettled: () => client.invalidateQueries({ queryKey: ["agentTasks", projectID], exact: true }),
    onError: error => {
      if (error instanceof TaskError && error.status === 409) {
        void client.invalidateQueries({ queryKey: ["agentTasks", projectID] });
      }
    },
  });
  const done = { onSuccess: () => navigate(base, { replace: true }) };
  const status = change.error instanceof TaskError ? change.error.status : undefined;
  const original = task ? localInput(task.started_at) : "";

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const name = String(data.get("name")).trim();
    const instruction = String(data.get("instruction"));
    const cron = String(data.get("cron")).trim();
    if (!name || !instruction.trim()) return setValidation(t("required"));
    if (repeat && !validCron(cron)) return setValidation(t("badCron"));
    const date = new Date(String(data.get("start")));
    if (!now && !Number.isFinite(date.getTime())) return setValidation(t("invalid"));
    setValidation("");
    change.mutate({
      name, instruction, enabled: data.has("enabled"), repeat,
      started_at: now ? new Date().toISOString() :
        task && date.getTime() === new Date(original).getTime() ? task.started_at : date.toISOString(),
      ...(repeat && { cron_formula: cron }),
    }, done);
  }

  return <form onSubmit={submit} className={styles.editor}>
    <Link to={base}>{t("title")}</Link>
    <h2>{task?.name ?? t("create")}</h2>
    {task && <div>{t(task.state)} · {t("next")} {displayTime(task.scheduled_at)}</div>}
    <fieldset disabled={change.isPending}>
      <label>{t("name")}<input required name="name" defaultValue={task?.name} /></label>
      <label>{t("instruction")}<textarea required rows={6} name="instruction" defaultValue={task?.instruction} /></label>
      <label><input type="checkbox" name="enabled" defaultChecked={task?.enabled ?? true} /> {t("enabled")}</label>
      <label><input type="checkbox" checked={now} onChange={e => setNow(e.target.checked)} /> {t("now")}</label>
      <label hidden={now}>{t("start")}<input type="datetime-local" name="start" step="any"
        required={!now} disabled={now} defaultValue={original} /></label>
      <label><input type="checkbox" checked={repeat} onChange={e => setRepeat(e.target.checked)} /> {t("repeat")}</label>
      <label hidden={!repeat}>{t("cron")}<input name="cron" required={repeat} disabled={!repeat}
        placeholder="0 9 * * *" defaultValue={task?.cron_formula} /></label>
      {(validation || change.isError) && <div role="alert">{validation ||
        t(status === 409 ? "busy" : status === 400 ? "invalid" : "failed")}</div>}
      {task?.state === "running" && <div>{t("busy")}</div>}
      <footer>
        {task && <Button variant="secondary" disabled={task.state === "running"} onClick={() => {
          if (window.confirm(t("warning", { name: task.name }))) {
            setValidation("");
            change.mutate("delete", done);
          }
        }}>{t("delete")}</Button>}
        <Button type="submit">{t("save")}</Button>
      </footer>
    </fieldset>
  </form>;
}
