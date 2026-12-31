import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router-dom";
import { useLayoutShellData } from "@/components/layout";
import { PanelMessage } from "@tasq/ui/pannel-message";
import { ManagedProject } from "@/features/projects/components/managed-project";
import { SettingsEditor } from "@/features/projects/components/settings-editor";

export default function ProjectSettingsPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { activeProject, refreshProjects, loadState } = useLayoutShellData();
  if (!activeProject) {
    return <PanelMessage title={t(loadState.kind === "ready" ? "projectSettings.projectNotFound" : "managed.loading")} />;
  }

  return (
    <div key={activeProject.id}>
      <ManagedProject project={activeProject} refresh={async action => {
        if (action === "archive") navigate("/settings?tab=projects");
        await refreshProjects();
      }} />
      <SettingsEditor projectID={activeProject.id} />
    </div>
  );
}
