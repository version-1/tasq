import { useEffect } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { loadRuns, performRunAction, TaskError, type RunAction } from "@/lib/agent-api";
import type { AgentTask } from "@/lib/types";
import { displayTime } from "../../schedule";
import styles from "./index.module.css";

export function TaskRuns({ task, stale }: { task: AgentTask; stale: boolean }) {
  const { t } = useTranslation(undefined, { keyPrefix: "agentTasks" });
  const client = useQueryClient();
  const { project_id: project, id, active_run_id: active } = task;
  const taskKey = ["agentTasks", project, String(id)];
  const history = useQuery({
    queryKey: [...taskKey, "runs"],
    queryFn: ({ signal }) => loadRuns(project, id, signal),
    retry: false, gcTime: 0, staleTime: 3000,
  });
  const refresh = () => client.invalidateQueries({ queryKey: taskKey });
  // The two requests can straddle a transition. Keep polling until both agree.
  const polling = !!active || history.data?.some(run => run.status === "queued" || run.status === "running");
  useEffect(() => {
    if (!polling) return;
    const timer = window.setInterval(() => {
      void client.invalidateQueries({ queryKey: ["agentTasks", project, String(id)] }, { cancelRefetch: false });
    }, 3000);
    return () => window.clearInterval(timer);
  }, [client, project, id, polling]);

  const action = useMutation({
    mutationFn: (command: RunAction) => performRunAction(project, id, command),
    onSettled: refresh,
  });
  const locked = stale || action.isPending;
  const conflict = action.error instanceof TaskError && action.error.status === 409;

  return <section className={styles.runs} aria-label={t("history")}>
    <div className={styles.actions}>
      <Button disabled={locked || !task.enabled || !!polling}
        onClick={() => action.mutate("run")}>{t("run")}</Button>
      <Button variant="secondary" disabled={locked || !active}
        onClick={() => active && action.mutate({ cancel: active })}>{t("cancel")}</Button>
      <Button variant="secondary" disabled={locked || task.state === "running"}
        onClick={() => { if (window.confirm(t("confirmReset"))) action.mutate("reset"); }}>
        {t("reset")}
      </Button>
    </div>
    {(stale || action.isError) && <div role="alert">{t(conflict && !stale ? "conflict" : "failed")}</div>}
    {action.isSuccess && action.variables === "reset" && <div role="status">{t("resetDone")}</div>}
    <header>
      <h3>{t("history")}</h3>
      <Button variant="secondary" size="compact" disabled={action.isPending || history.isFetching}
        onClick={() => { action.reset(); void refresh(); }}>{t("refresh")}</Button>
    </header>
    {history.isError && <div role="alert">{t("historyError")}</div>}
    {history.isPending && <div>{t("loading")}</div>}
    {history.data?.length === 0 && <div>{t("noRuns")}</div>}
    {history.data?.map(run => <details key={run.id}>
      <summary>
        #{run.id} · {t(run.status === "failed" ? "runFailed" : run.status)} · {t(run.trigger)}
        {" · "}{t("created")} {displayTime(run.created_at)}
        {"reason" in run && " · " + t(run.reason === "busy" ? "reasonBusy" : "downtime")}
      </summary>
      <dl>
        <dt>{t("started")}</dt><dd>{displayTime("started_at" in run ? run.started_at : null)}</dd>
        <dt>{t("finished")}</dt><dd>{displayTime("finished_at" in run ? run.finished_at : null)}</dd>
        <dt>{t("snapshot")}</dt><dd>{"instruction" in run ? run.instruction : "—"}</dd>
        <dt>{t("answer")}</dt><dd>{"final_answer" in run && run.final_answer || "—"}</dd>
        <dt>{t("error")}</dt><dd>{"error" in run ? run.error : "—"}</dd>
      </dl>
    </details>)}
  </section>;
}
