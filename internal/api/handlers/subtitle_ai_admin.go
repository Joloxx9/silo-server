package handlers

import (
	"context"
	"net/http"

	"github.com/Silo-Server/silo-server/internal/subtitles/ai"
)

// SubtitleAIAdminOverview returns server-wide AI subtitle jobs and counts for
// the admin Tasks page. The route is admin-only, so no catalog filter applies.
func (h *SubtitleAIHandler) SubtitleAIAdminOverview(ctx context.Context, recentLimit int) (ai.AdminOverview, error) {
	if h == nil || h.service == nil {
		return ai.AdminOverview{}, apiError(http.StatusServiceUnavailable, "dependency_unavailable", "Subtitle AI is not configured")
	}
	return h.service.AdminOverview(ctx, recentLimit)
}
