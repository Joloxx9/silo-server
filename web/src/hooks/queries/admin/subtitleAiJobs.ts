import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { v2, V2ProblemError } from "@/api/v2/request";
import type { components } from "@/api/v2/schema";
import { usePageActivity } from "@/hooks/usePageActivity";

export type AdminSubtitleAIOverview = components["schemas"]["AdminSubtitleAIOverview"];
export type AdminSubtitleAIJob = components["schemas"]["AdminSubtitleAIJob"];

const overviewKey = ["admin", "subtitle-ai-jobs"] as const;

// Fork-only: server-wide AI subtitle jobs for the admin Tasks page. Polls fast
// while something is running so the progress bars move.
export function useAdminSubtitleAIOverview() {
  const { isVisible } = usePageActivity();
  return useQuery({
    queryKey: overviewKey,
    queryFn: () => v2("GET /api/v2/admin/subtitles/ai/jobs"),
    staleTime: 0,
    retry: false,
    refetchInterval: (query) => {
      if (!isVisible) return false;
      return (query.state.data?.active.length ?? 0) > 0 ? 3_000 : 30_000;
    },
  });
}

export function useCancelAdminSubtitleAIJob(failureText: string) {
  const client = useQueryClient();
  return useMutation({
    retry: false,
    mutationFn: (jobID: string) =>
      v2("POST /api/v2/subtitles/ai/jobs/{job_id}/cancel", {
        path: { job_id: jobID },
        retryAuthentication: false,
      }),
    onError: (error) => {
      toast.error(error instanceof V2ProblemError ? error.message : failureText);
    },
    onSettled: () => {
      void client.invalidateQueries({ queryKey: overviewKey });
    },
  });
}
