import { useEffect, useState } from "react";
import { Link, useMatch } from "react-router-dom";
import { Breadcrumb } from "@tasq/ui/breadcrumb";
import { Header } from "@tasq/ui/header";
import { Sidebar } from "@tasq/ui/sidebar";
import { useTheme } from "@tasq/ui/use-theme";
import styles from "./App.module.css";

const labels = {
  en: {
    home: "All Tasks", project: "Project", task: "Task",
    navigation: "Navigation", path: "Breadcrumb", theme: "Dark mode", language: "Language",
  },
  ja: {
    home: "すべてのタスク", project: "プロジェクト", task: "タスク",
    navigation: "ナビゲーション", path: "パンくず", theme: "ダークモード", language: "言語",
  },
};

export function App() {
  const detail = useMatch("/projects/:projectId/tasks/:taskId");
  const { isDark, setIsDark } = useTheme();
  const [language, setLanguage] = useState<keyof typeof labels>(() =>
    localStorage.getItem("tasq.language") === "ja" ? "ja" : "en",
  );
  const text = labels[language];
  const home = { label: text.home, href: "/" };
  const title = detail ? `${text.task} #${detail.params.taskId}` : text.home;
  const items = detail
    ? [home, { label: `${text.project} #${detail.params.projectId}` }, { label: title }]
    : [home];

  useEffect(() => {
    document.documentElement.lang = language;
    document.title = `${title} · Tasq Agent`;
  }, [language, title]);

  return (
    <div className={styles.frame}>
      <Sidebar
        Link={Link}
        brand="Tasq Agent"
        home={{ label: "Tasq Agent", href: "/" }}
        navigationLabel={text.navigation}
        navigation={[{ ...home, active: !detail }]}
        themeLabel={text.theme}
        isDarkMode={isDark}
        onDarkModeChange={setIsDark}
      />
      <main>
        <Header
          Link={Link}
          breadcrumb={<Breadcrumb Link={Link} label={text.path} items={items} />}
          title={title}
          tabs={[]}
          viewsLabel={text.navigation}
          utilities={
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
          }
        />
      </main>
    </div>
  );
}
