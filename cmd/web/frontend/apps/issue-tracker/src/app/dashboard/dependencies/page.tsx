import { useParams } from "react-router-dom";
import { useLayoutData } from "@/components/layout";
import { Dependencies } from "@/features/dashboard/components/dependencies";

export default function DependenciesPage() {
  const { projectKey } = useParams();
  const { issues, onStatusChange, onResolveIssue } = useLayoutData();
  return (
    <Dependencies
      key={projectKey}
      showProjectFilter={!projectKey}
      issues={issues}
      onStatusChange={onStatusChange}
      onResolveIssue={onResolveIssue}
    />
  );
}
