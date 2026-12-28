import { Link } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { Sidebar as SidebarView } from "@tasq/ui/sidebar";
import { getBuildInfo } from "@/lib/build-info";
import type { Project } from "@/lib/types";

type SidebarProps = {
  activePage: "issues" | "dashboard" | "settings";
  activeProjectID: number | null;
  projectScoped?: boolean;
  isDarkMode: boolean;
  projects: Project[];
  onAddProject: () => void;
  onDarkModeChange: (isDark: boolean) => void;
};

export function Sidebar({
  activePage,
  activeProjectID,
  projectScoped,
  isDarkMode,
  onAddProject,
  onDarkModeChange,
  projects,
}: SidebarProps) {
  const { t } = useTranslation();

  return (
    <SidebarView
      Link={Link}
      brand="tasq"
      home={{ label: t("sidebar.home"), href: "/dashboard" }}
      navigationLabel={t("sidebar.primaryNavigation")}
      navigation={[{
        label: t("header.dashboard"),
        href: "/dashboard",
        icon: "layout-dashboard",
        active: activePage === "dashboard",
      }]}
      section={{
        label: t("sidebar.projects"),
        title: t("sidebar.projectsTitle"),
        addLabel: t("sidebar.addProject"),
        onAdd: onAddProject,
        items: projects.map((project) => ({
          label: project.name,
          href: `/projects/${encodeURIComponent(project.key)}/issues`,
          active: project.id === activeProjectID,
        })),
      }}
      settings={{ label: t("sidebar.settings"), href: "/settings" }}
      serviceSwitch={{
        current: "Issue Tracker",
        target: "Agent",
        service: "agent",
        path: activeProjectID ? "/?project=" + activeProjectID : projectScoped ? null : "/",
        labels: {
          switchService: t("sidebar.switchService"),
          checking: t("sidebar.checking"),
          unavailable: t("sidebar.unavailable"),
          retry: t("sidebar.retry"),
        },
      }}
      themeLabel={t("sidebar.darkMode")}
      isDarkMode={isDarkMode}
      onDarkModeChange={onDarkModeChange}
      buildInfo={getBuildInfo()}
    />
  );
}
