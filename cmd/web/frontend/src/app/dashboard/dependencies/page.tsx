import { useLayoutData } from "@/components/layout";
import { Dependencies } from "@/features/dashboard/components/dependencies";

export default function DependenciesPage() {
  const { issues, onStatusChange, onResolveIssue } = useLayoutData();
  return <Dependencies issues={issues} onStatusChange={onStatusChange} onResolveIssue={onResolveIssue} />;
}
