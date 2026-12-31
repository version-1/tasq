"use client";

import { useTabs } from "@/context/tabs";
import { ManagedProjects } from "@/features/projects/components/managed-projects";
import { SettingsEditor } from "@/features/projects/components/settings-editor";
import { useLayoutShellData, useLayoutData } from "@/components/layout";
import { SettingsView } from "@/features/settings/components/settings-view";

export default function SettingsPage() {
  const { loadState, refreshProjects, onAddProject } = useLayoutShellData();
  const global = useTabs().activeKey === "global";
  const {
    summary,
    refreshIntervalMs,
    notifications,
    language,
    onRefreshIntervalChange,
    onLanguageChange,
  } = useLayoutData();

  return (
    <>
      {!global && loadState.kind === "ready" && (
        <ManagedProjects projects={loadState.projects} refresh={refreshProjects} onAddProject={onAddProject} />
      )}
      {/* Keep unsaved overrides when moving between settings tabs. */}
      <div hidden={!global}>
        <SettingsEditor />
        <SettingsView
          refreshIntervalMs={refreshIntervalMs}
          notifications={notifications}
          language={language}
          generatedAt={summary.generatedAt}
          onRefreshIntervalChange={onRefreshIntervalChange}
          onLanguageChange={onLanguageChange}
        />
      </div>
    </>
  );
}
