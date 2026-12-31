import { type ComponentProps, useEffect, useRef, useState } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { Header } from "@tasq/ui/header";
import { Button } from "@tasq/ui/button";
import { taskLabels } from "../../lib/taskLabels";
import type { Language } from "../../lib/labels";
import {
  loadRuns, loadTask, performRunAction, removeTask, saveTask, TaskError,
  type Task, type ReplaceTask, type Run, type RunAction,
} from "../../lib/tasks";
import { CreateTasks } from "./CreateTasks";
import { TaskEditor, type Destination } from "./components/task-editor";
import { TaskRuns } from "./components/task-runs";
import styles from "./TaskPage.module.css";

function TaskTabLink(props: ComponentProps<typeof Link>) {
  const { state } = useLocation();
  return <Link {...props} state={state} />;
}

type Props = {
  header: Pick<ComponentProps<typeof Header>, "title" | "viewsLabel" | "breadcrumb" | "utilities">;
  project: number;
  destinations: Destination[];
  id?: number;
  language: Language;
  onChange: () => void;
};

export function TaskPage({ header, project, destinations, id, language, onChange }: Props) {
  const text = taskLabels[language];
  const navigate = useNavigate();
  const mounted = useRef(true);
  useEffect(() => {
    mounted.current = true;
    return () => { mounted.current = false; };
  }, []);
  const { state, pathname, search } = useLocation();
  const listSearch = state?.listSearch;
  const back = listSearch === "" || listSearch?.startsWith("?") ? "/" + listSearch : "/?project=" + project;
  const [source, setSource] = useState<Task>();
  useEffect(() => { setSource(undefined); }, [search]);
  const history = !!id && !source && new URLSearchParams(search).get("tab") === "history";
  const [task, setTask] = useState<Task>();
  const [runs, setRuns] = useState<Run[]>();
  const [attempt, setAttempt] = useState(0);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<"missing" | "failed">();
  const [historyError, setHistoryError] = useState(false);
  const [pending, setPending] = useState(false);
  const [message, setMessage] = useState<"saved" | "resetDone" | "invalid" | "conflict" | "failed">();
  const [draftBase, setDraftBase] = useState<string>();
  const settings = task && JSON.stringify([
    task.name, task.instruction, task.enabled, task.started_at, task.repeat, task.cron_formula,
  ]);
  const conflict = draftBase !== undefined && draftBase !== settings;
  const refresh = () => {
    setMessage(undefined);
    setAttempt(value => value + 1);
  };

  useEffect(() => {
    if (!id || pending) return;
    const controller = new AbortController();
    const { signal } = controller;
    let timer: number | undefined;
    async function read(taskId: number) {
      setLoading(true);
      try {
        const saved = await loadTask(project, taskId, signal);
        if (signal.aborted) return;
        setTask(saved);
        onChange();
        setLoadError(undefined);
        let active = !!saved.active_run_id;
        if (history) {
          try {
            const rows = await loadRuns(project, taskId, signal);
            if (signal.aborted) return;
            setRuns(rows);
            setHistoryError(false);
            active ||= rows.some(run => run.status === "queued" || run.status === "running");
          } catch {
            if (!signal.aborted) setHistoryError(true);
          }
        }
        if (active && !signal.aborted) timer = window.setTimeout(() => read(taskId), 3000);
      } catch (error) {
        if (!signal.aborted) setLoadError(error instanceof TaskError && error.status === 404 ? "missing" : "failed");
      } finally {
        if (!signal.aborted) setLoading(false);
      }
    }
    void read(id);
    return () => {
      controller.abort();
      window.clearTimeout(timer);
    };
  }, [project, id, attempt, history, pending, onChange]);

  async function change(command: ReplaceTask | RunAction | "delete") {
    if (!id) return;
    setPending(true);
    setMessage(undefined);
    try {
      if (typeof command === "object" && "name" in command) {
        const saved = await saveTask(project, id, command);
        setTask(saved);
        setDraftBase(undefined);
        setMessage("saved");
      } else if (command === "delete") {
        await removeTask(project, id);
        if (mounted.current) navigate(back, { replace: true });
      } else {
        await performRunAction(project, id, command);
        if (command === "reset") setMessage("resetDone");
      }
      onChange();
    } catch (error) {
      const status = error instanceof TaskError ? error.status : undefined;
      setMessage(status === 409 ? "conflict" : status === 400 ? "invalid" : "failed");
    } finally {
      setLoading(true);
      setPending(false);
    }
  }

  const locked = pending || !!loadError;
  const tabs = task && !source ? [
    { label: text.settings, href: pathname, active: !history },
    { label: text.history, href: pathname + "?tab=history", active: history },
  ] : [];

  return <>
    <Header
      {...header}
      Link={TaskTabLink}
      title={task?.name ?? header.title}
      tabs={tabs}
      trailingAction={task && !source && !history && (
        <Button variant="secondary" disabled={locked} onClick={() => setSource(task)}>{text.copy}</Button>
      )}
    />
    <section className={styles.page}>
      {(!id || source) && <CreateTasks project={project} source={source} destinations={destinations}
        text={text} onChange={onChange} onBack={() => setSource(undefined)} />}
      {!source && loadError && <div role="alert">{text[loadError]} <Button onClick={refresh}>{text.retry}</Button></div>}
      {id && !task && !loadError && <p role="status">{text.loading}</p>}
      {!source && message && message !== "resetDone" &&
        <p role={message === "saved" ? "status" : "alert"}>{text[message]}</p>}
      {task && <div hidden={history || !!source} role="region" aria-label={text.settings}
        onChangeCapture={() => { setDraftBase(draftBase ?? settings); setMessage(undefined); }}>
        {conflict && <div role="alert">{text.conflict}
          <Button variant="secondary" onClick={() => setDraftBase(undefined)}>{text.discard}</Button>
        </div>}
        <TaskEditor project={project} key={draftBase ?? settings} task={task} text={text} locked={locked || conflict}
          onSave={change} onDelete={() => change("delete")} />
      </div>}
      {history && task && (
        <TaskRuns task={task} text={text} runs={runs} loading={loading} failed={historyError}
          locked={locked || loading} resetDone={message === "resetDone"} onAction={change} refresh={refresh} />
      )}
    </section>
  </>;
}
