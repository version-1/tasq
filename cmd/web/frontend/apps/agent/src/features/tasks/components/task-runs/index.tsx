import { useState } from "react";
import { usePreview } from "../../usePreview";
import { Button } from "@tasq/ui/button";
import type { Task, Run, RunAction } from "../../../../lib/tasks";
import type { TaskLabels } from "../../../../lib/taskLabels";
import { ServiceTime } from "../../ServiceTime";
import styles from "./index.module.css";

type Props = {
  task: Task;
  text: TaskLabels;
  runs?: Run[];
  loading: boolean;
  failed: boolean;
  locked: boolean;
  resetDone: boolean;
  onAction: (action: RunAction) => void;
  refresh: () => void;
};

export function TaskRuns({ task, text, runs, loading, failed, locked, resetDone, onAction, refresh }: Props) {
  const clock = usePreview(task.project_id);
  const [opened, setOpened] = useState(() => new Set<number>());
  const active = task.active_run_id;
  const busy = !!active || runs?.some(run => run.status === "queued" || run.status === "running");
  return <section className={styles.runs} aria-label={text.history}>
    <div className={styles.actions}>
      <Button disabled={locked || !task.enabled || busy}
        onClick={() => onAction("run")}>{text.run}</Button>
      <Button variant="secondary" disabled={locked || !active}
        onClick={() => active && onAction({ cancel: active })}>{text.cancel}</Button>
      <Button variant="secondary" disabled={locked || task.state === "running"}
        onClick={() => { if (window.confirm(text.confirmReset)) onAction("reset"); }}>
        {text.reset}
      </Button>
    </div>
    {resetDone && <div role="status">{text.resetDone}</div>}
    <header>
      <h3>{text.history}</h3>
      <Button variant="secondary" size="compact" disabled={locked || loading}
        onClick={refresh}>{text.refresh}</Button>
    </header>
    {clock.error && <div role="alert">{text.failed} <Button onClick={clock.retry}>{text.retry}</Button></div>}
    {failed && <div role="alert">{text.historyError}</div>}
    {loading && !runs && <div>{text.loading}</div>}
    {runs?.length === 0 && <div>{text.noRuns}</div>}
    {runs?.map(run => <details key={run.id} onToggle={event => {
      if (event.currentTarget.open && !opened.has(run.id)) {
        setOpened(previous => new Set(previous).add(run.id));
      }
    }}>
      <summary>
        #{run.id} · {text[run.status === "failed" ? "runFailed" : run.status]} · {text[run.trigger]}
        {" · "}{text.created} <ServiceTime project={task.project_id} instant={run.created_at} zone={clock.data} />
        {"reason" in run && " · " + text[run.reason === "busy" ? "reasonBusy" : "downtime"]}
      </summary>
      {opened.has(run.id) && <dl>
        <dt>{text.started}</dt><dd><ServiceTime project={task.project_id} instant={"started_at" in run ? run.started_at : null} zone={clock.data} /></dd>
        <dt>{text.finished}</dt><dd><ServiceTime project={task.project_id} instant={"finished_at" in run ? run.finished_at : null} zone={clock.data} /></dd>
        <dt>{text.snapshot}</dt><dd>{"instruction" in run ? run.instruction : "—"}</dd>
        <dt>{text.answer}</dt><dd>{"final_answer" in run && run.final_answer || "—"}</dd>
        <dt>{text.error}</dt><dd>{"error" in run ? run.error : "—"}</dd>
      </dl>}
    </details>)}
  </section>;
}
