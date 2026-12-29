import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { issueStatuses, type IssueSummary } from "@/lib/types";
import { Button } from "@tasq/ui/button";
import { Canvas } from "./Canvas";
import type { Actions } from "./Card";
import { buildGraph, topology, trace, summarize } from "./graph";
import styles from "./index.module.css";

const storageKey = "tasq.dashboard.dependencies";
function preferences() {
  let saved;
  try {
    saved = JSON.parse(localStorage.getItem(storageKey) ?? "{}");
  } catch {
    saved = {};
  }
  return {
    groups: saved?.groups === true,
    independent: saved?.independent === true,
    completed: saved?.completed === true,
  };
}

type DependenciesProps = Actions & {
  issues: IssueSummary[];
  showProjectFilter?: boolean;
};

export function Dependencies({ issues, showProjectFilter = true, ...actions }: DependenciesProps) {
  const { t } = useTranslation();
  const [options, setOptions] = useState(preferences);
  const [project, setProject] = useState("");
  const [status, setStatus] = useState("");
  const [query, setQuery] = useState("");
  const [focus, setFocus] = useState<{ id: number } | null>(null);
  const [hovered, hover] = useState<number | null>(null);
  const [collapsed, collapse] = useState<number[]>([]);
  const key = topology(issues);
  const { links, groups } = useMemo(() => buildGraph(key), [key]);
  const byID = new Map(issues.map((i) => [i.id, i]));
  const all = groups.map((ids) => summarize(ids.map((id) => byID.get(id)!)));
  const independent = all.filter((g) => g.tasks.length === 1).length;
  const completed = all.filter((g) => g.tasks.length > 1 && g.complete).length;
  const matches = (i: IssueSummary) =>
    (!project || i.projectKey === project) && (!status || i.status === status);
  const visible = all.filter(
    (g) =>
      (g.tasks.length === 1 ? options.independent : !g.complete || options.completed) &&
      g.tasks.some(matches),
  );
  const tasks = visible.flatMap((g) => g.tasks);
  const highlight = hovered !== null && tasks.some((i) => i.id === hovered) ? trace(links, hovered) : null;
  const props = { ...actions, focus, highlight, hover, matches, grouped: options.groups };
  function change(next: typeof options) {
    setOptions(next);
    hover(null);
    try {
      localStorage.setItem(storageKey, JSON.stringify(next));
    } catch {
      /* Storage may be disabled. */
    }
  }
  function search(value: string) {
    setQuery(value);
    const term = value.trim().replace(/^#/, "").toLowerCase();
    const match =
      term &&
      (tasks.find((i) => String(i.id) === term) ?? tasks.find((i) => i.title.toLowerCase().includes(term)));
    setFocus(match ? { id: match.id } : null);
    if (match)
      collapse((old) =>
        old.filter((id) => !visible.some((g) => g.tasks[0].id === id && g.tasks.includes(match))),
      );
  }
  return (
    <section className={styles.view} aria-label={t("graph.title")}>
      <div className={styles.toolbar}>
        {(["overview", "groups"] as const).map((mode) => (
          <Button
            key={mode}
            size="compact"
            variant={options.groups === (mode === "groups") ? "primary" : "secondary"}
            aria-pressed={options.groups === (mode === "groups")}
            onClick={() => change({ ...options, groups: mode === "groups" })}
          >
            {t(`graph.${mode}`)}
          </Button>
        ))}
        {(["independent", "completed"] as const).map((name) => (
          <label key={name}>
            <input
              type="checkbox"
              checked={options[name]}
              onChange={() => change({ ...options, [name]: !options[name] })}
            />
            {t(`graph.${name}`)} ({name === "independent" ? independent : completed})
          </label>
        ))}
        {showProjectFilter && (
          <select aria-label={t("graph.projects")} value={project} onChange={(e) => setProject(e.target.value)}>
            <option value="">{t("graph.projects")}</option>
            {[...new Set(issues.map((i) => i.projectKey))].sort().map((p) => (
              <option key={p}>{p}</option>
            ))}
          </select>
        )}
        <select aria-label={t("graph.statuses")} value={status} onChange={(e) => setStatus(e.target.value)}>
          <option value="">{t("graph.statuses")}</option>
          {issueStatuses.map((s) => (
            <option key={s} value={s}>
              {t(`statuses.${s}`)}
            </option>
          ))}
        </select>
        <input
          type="search"
          aria-label={t("graph.search")}
          placeholder={t("graph.search")}
          value={query}
          onChange={(e) => search(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter") search(query);
          }}
        />
      </div>
      {!tasks.length ? (
        <p>{t("graph.empty")}</p>
      ) : !options.groups ? (
        <Canvas key={JSON.stringify([options, project, status])} {...props} tasks={tasks} />
      ) : (
        visible
          .sort((a, b) => a.rank - b.rank)
          .map(({ tasks, count }) => {
            const { id, title } = tasks[0];
            const open = !collapsed.includes(id);
            return (
              <section key={id}>
                <button
                  className={styles.heading}
                  aria-expanded={open}
                  onClick={() => collapse(open ? [...collapsed, id] : collapsed.filter((n) => n !== id))}
                >
                  {open ? "▾" : "▸"}{" "}
                  <strong>
                    #{id} {title}
                  </strong>
                  <progress value={count} max={tasks.length} />
                  {count}/{tasks.length}
                </button>
                {open && <Canvas {...props} tasks={tasks} />}
              </section>
            );
          })
      )}
    </section>
  );
}
