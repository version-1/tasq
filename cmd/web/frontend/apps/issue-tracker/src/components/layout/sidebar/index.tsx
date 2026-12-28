import { Link } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { Sidebar as SidebarView } from "@tasq/ui/sidebar";
import { getBuildInfo } from "@/lib/build-info";
import type { Project } from "@/lib/types";

type SidebarProps = {
  activePage: "issues" | "dashboard" | "settings";
  activeProjectID: number | null;
  isDarkMode: boolean;
  projects: Project[];
  onAddProject: () => void;
  onDarkModeChange: (isDark: boolean) => void;
};

export function Sidebar({
  activePage,
  activeProjectID,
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
      themeLabel={t("sidebar.darkMode")}
      isDarkMode={isDarkMode}
      onDarkModeChange={onDarkModeChange}
      buildInfo={getBuildInfo()}
    />
  );
}
