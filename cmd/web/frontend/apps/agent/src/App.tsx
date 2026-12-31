import { useTaskOperations } from "./features/tasks/useTaskOperations";
import { TaskPage } from "./features/tasks/TaskPage";
import { taskLabels } from "./lib/taskLabels";
import { useEffect, useRef, useState } from "react";
import { Link, useLocation, useMatch } from "react-router-dom";
import { Button } from "@tasq/ui/button";
import { labels } from "./lib/labels";
import { useOverview } from "./features/tasks/useOverview";
import type { Project } from "./lib/generated/agent";
import { TaskList } from "./features/tasks/components/task-list";
import { Breadcrumb } from "@tasq/ui/breadcrumb";
import { Header } from "@tasq/ui/header";
import { TasqLogo } from "@tasq/ui/tasq-logo";
import { Sidebar } from "@tasq/ui/sidebar";
import { useTheme } from "@tasq/ui/use-theme";
import styles from "./App.module.css";

export function App() {
  const detail = useMatch("/projects/:projectId/tasks/:taskId");
  const location = useLocation();
  const scroll = useRef<{ url: string; y: number } | null>(null);
  const { result, retry, invalidate } = useOverview(!!detail);
  const operations = useTaskOperations(invalidate);
  const projects = typeof result === "string" ? [] : result.projects;
  const names = new Map<string, number>();
  for (const { name } of projects) names.set(name, (names.get(name) ?? 0) + 1);
  function projectLabel({ name, key }: Project) {
    return names.get(name) === 1 ? name : `${name} (${key})`;
  }
  const search = detail ? location.state?.listSearch ?? "" : location.search;
  const params = new URLSearchParams(search);
  const owner = params.get("project");
  const selected = projects.find(project => String(project.id) === owner);
  function listUrl(id?: number) {
    const next = new URLSearchParams(params);
    if (id) next.set("project", String(id));
    else next.delete("project");
    return next.size ? "/?" + next : "/";
  }
  const { isDark, setIsDark } = useTheme();
  const [language, setLanguage] = useState<keyof typeof labels>(() =>
    localStorage.getItem("tasq.language") === "ja" ? "ja" : "en",
  );
  const text = labels[language];
  const home = { label: text.home, href: listUrl() };
  const creating = detail?.params.taskId === "new";
  const taskId = Number(detail?.params.taskId);
  const validTask = Number.isSafeInteger(taskId) && taskId > 0 && String(taskId) === detail?.params.taskId;
  const title = creating ? taskLabels[language].create : detail ? `${text.task} #${detail.params.taskId}` : selected ? projectLabel(selected) : text.home;
  const projectId = detail?.params.projectId ?? owner;
  const current = projects.find(item => String(item.id) === projectId);
  const project = {
    label: current ? projectLabel(current) : `${text.project} #${projectId}`,
    href: listUrl(Number(projectId)),
  };
  const items = detail
    ? [home, project, { label: title }]
    : owner ? [home, project] : [home];

  useEffect(() => {
    document.documentElement.lang = language;
    document.title = `${title} · Tasq Agent`;
  }, [language, title]);

  const showTaskPage = detail && current && (creating || validTask) && !operations.pending;
  const header = {
    title,
    viewsLabel: text.navigation,
    breadcrumb: <Breadcrumb Link={Link} label={text.path} items={items} />,
    utilities: (
      <select
        className={styles.language}
        aria-label={text.language}
        value={language}
        onChange={(event) => {
          const next = event.target.value === "ja" ? "ja" : "en";
          localStorage.setItem("tasq.language", next);
          setLanguage(next);
        }}
      >
        <option value="en">English</option>
        <option value="ja">日本語</option>
      </select>
    ),
  };

  return (
    <div className={styles.frame}>
      <Sidebar
        Link={Link}
        brand={<><TasqLogo /> Agent</>}
        home={{ label: "Tasq Agent", href: "/" }}
        navigationLabel={text.navigation}
        navigation={[{ ...home, icon: "layout-dashboard", active: !detail && !owner }]}
        section={{
          label: text.projects,
          title: text.projects,
          items: projects.map(item => ({
            label: projectLabel(item), href: listUrl(item.id), active: String(item.id) === projectId,
          })),
        }}
        serviceSwitch={{
          target: "Issue Tracker",
          service: "issue-tracker",
          path: current
            ? "/projects/" + encodeURIComponent(current.key) + "/issues"
            : projectId ? null : "/dashboard",
          labels: text.services,
        }}
        themeLabel={text.theme}
        isDarkMode={isDark}
        onDarkModeChange={setIsDark}
      />
      <main>
        {!showTaskPage && <Header {...header} Link={Link} tabs={[]} />}
        {
          result === "loading" ? <p className={styles.message} role="status">{text.loading}</p> :
          result === "error" ? <div className={styles.message} role="alert">
            <p>{text.error}</p>
            <Button variant="secondary" onClick={retry}>{text.retry}</Button>
          </div> :
          detail && operations.pending ? <p className={styles.message} role="status">{text.updating}</p> :
          detail ? showTaskPage
            ? <TaskPage header={header} key={location.pathname} language={language} project={current.id}
                destinations={projects.map(item => ({ id: item.id, label: projectLabel(item) }))}
                id={creating ? undefined : taskId} onChange={invalidate} />
            : <p className={styles.message} role="alert">{taskLabels[language].missing}</p> :
          owner && !selected ? <p className={styles.message} role="status">{text.missing}</p> :
          <>
          {selected && <Link className={styles.create} to={`/projects/${selected.id}/tasks/new`}
            state={{ listSearch: search }}>{taskLabels[language].create}</Link>}
          <TaskList operations={operations} language={language} scroll={scroll} tasks={selected
            ? result.tasks.filter(task => task.project.id === selected.id)
            : result.tasks} />
          </>
        }
      </main>
    </div>
  );
}
