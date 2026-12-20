import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { autoMerge } from "@/lib/api";

export function useAutoMerge(id: number, enabled: boolean) {
  const client = useQueryClient();
  const queryKey = ["issues", id, "auto-merge"];
  const query = useQuery({
    queryKey,
    queryFn: () => autoMerge(id),
    enabled,
    retry: false,
    refetchInterval: ({ state }) =>
      ["running", "pending", "stopping"].includes(state.data ?? "") ? 3000 : 30000,
  });
  const mutation = useMutation({
    mutationFn: (action: "start" | "stop") => autoMerge(id, action),
    onMutate: () => client.cancelQueries({ queryKey }),
    onSuccess: (state) => client.setQueryData(queryKey, state),
    onSettled: () => client.invalidateQueries({ queryKey }),
  });
  return {
    state: !enabled ? "invalid" as const : query.isError ? "offline" as const : query.data,
    saving: mutation.isPending,
    change: mutation.mutate,
  };
}
