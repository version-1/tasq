import { useParams } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { useLayoutShellData } from "@/components/layout";
import { PanelMessage } from "@/components/ui/pannel-message";
import { TaskView } from "@/features/agent/components/task-view";

export default function TasksPage() {
  const { t } = useTranslation();
  const { projectKey, taskId } = useParams();
  const { activeProject, loadState } = useLayoutShellData();
  if (loadState.kind === "error") return <PanelMessage title={t("agentTasks.failed")} />;
  if (loadState.kind !== "ready") return <PanelMessage title={t("agentTasks.loading")} />;
  if (!activeProject || activeProject.key !== projectKey) {
    return <PanelMessage title={t("projectSettings.projectNotFound")} />;
  }
  if (taskId && taskId !== "new" && (!/^[1-9]\d*$/.test(taskId) || !Number.isSafeInteger(Number(taskId)))) {
    return <PanelMessage title={t("agentTasks.failed")} />;
  }
  return <TaskView key={activeProject.id + "/" + taskId} projectID={activeProject.id}
    base={"/projects/" + encodeURIComponent(activeProject.key) + "/tasks"} taskId={taskId} />;
}
