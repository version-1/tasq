"use client";

import { useTranslation } from "react-i18next";
import { ManagedProject } from "@/features/projects/components/managed-project";
import { SettingsEditor } from "@/features/projects/components/settings-editor";
import { useLayoutShellData, useLayoutData } from "@/components/layout";
import { SettingsView } from "@/features/settings/components/settings-view";

export default function SettingsPage() {
  const { t } = useTranslation();
  const { loadState, refreshProjects } = useLayoutShellData();
  const {
    summary,
    refreshIntervalMs,
    language,
    onRefreshIntervalChange,
    onLanguageChange,
  } = useLayoutData();

  return (
    <>
      <h2>{t("managed.title")}</h2>
      {loadState.kind === "ready" && loadState.projects.map(project => (
        <ManagedProject key={project.id} project={project} refresh={refreshProjects} />
      ))}
      <SettingsEditor />
      <SettingsView
        refreshIntervalMs={refreshIntervalMs}
        language={language}
        generatedAt={summary.generatedAt}
        onRefreshIntervalChange={onRefreshIntervalChange}
        onLanguageChange={onLanguageChange}
      />
    </>
  );
}
