package apiv2

import (
	"context"
	"errors"
	"net/http"

	"github.com/Silo-Server/silo-server/internal/subtitles/ai"
)

// subtitleAIAdminRecentLimit is how many finished jobs the overview returns.
const subtitleAIAdminRecentLimit = 30

type subtitleAIAdminService interface {
	SubtitleAIAdminOverview(context.Context, int) (ai.AdminOverview, error)
}

type AdminSubtitleAIJob struct {
	SubtitleAIJob
	Title         string `json:"title" doc:"Movie or series title; empty when the file is no longer in the catalog"`
	EpisodeTitle  string `json:"episode_title" doc:"Episode title; empty for movies"`
	SeasonNumber  *int   `json:"season_number,omitempty" doc:"Season number for episode files"`
	EpisodeNumber *int   `json:"episode_number,omitempty" doc:"Episode number for episode files"`
	ContentID     string `json:"content_id" doc:"Movie or series content ID; empty when unknown"`
	RequestedBy   string `json:"requested_by" doc:"Username of the requesting account; empty when unknown"`
	ErrorDetail   string `json:"error_detail" doc:"Stored failure text, shown to administrators only"`
}

type SubtitleAIStatusCounts struct {
	Pending   int `json:"pending"`
	Running   int `json:"running"`
	Completed int `json:"completed"`
	Failed    int `json:"failed"`
	Cancelled int `json:"cancelled"`
}

type SubtitleAILanguageCount struct {
	Language string `json:"language"`
	Count    int    `json:"count"`
}

type AdminSubtitleAIOverview struct {
	Active    []AdminSubtitleAIJob      `json:"active" doc:"Pending and running jobs, oldest first"`
	Recent    []AdminSubtitleAIJob      `json:"recent" doc:"Most recently finished jobs, newest first"`
	Last24h   SubtitleAIStatusCounts    `json:"last_24h"`
	Last7d    SubtitleAIStatusCounts    `json:"last_7d"`
	AllTime   SubtitleAIStatusCounts    `json:"all_time"`
	Languages []SubtitleAILanguageCount `json:"languages" doc:"Completed jobs per target language, most used first"`
}

type AdminSubtitleAIOverviewOutput struct{ Body AdminSubtitleAIOverview }

func projectAdminSubtitleAIJobs(jobs []ai.AdminJob) []AdminSubtitleAIJob {
	out := make([]AdminSubtitleAIJob, 0, len(jobs))
	for i := range jobs {
		j := &jobs[i]
		out = append(out, AdminSubtitleAIJob{
			SubtitleAIJob: projectSubtitleAIJob(&j.Job),
			Title:         j.Title,
			EpisodeTitle:  j.EpisodeTitle,
			SeasonNumber:  j.SeasonNumber,
			EpisodeNumber: j.EpisodeNumber,
			ContentID:     j.ContentID,
			RequestedBy:   j.RequestedByName,
			ErrorDetail:   j.ErrorMessage,
		})
	}
	return out
}

func projectSubtitleAIStatusCounts(c ai.AdminStatusCounts) SubtitleAIStatusCounts {
	return SubtitleAIStatusCounts{Pending: c.Pending, Running: c.Running, Completed: c.Completed, Failed: c.Failed, Cancelled: c.Cancelled}
}

func registerSubtitleAIAdmin(reg *Registry) {
	op := Operation{Operation: humaOp(http.MethodGet, Prefix+"/admin/subtitles/ai/jobs", "getAdminSubtitleAIOverview", "admin", "List active and recent AI subtitle jobs across the server, with counts."), Class: ClassActingAdmin, ServiceBacked: true}
	Register(reg, op, func(ctx context.Context, _ *struct{}) (*AdminSubtitleAIOverviewOutput, error) {
		svc, ok := reg.deps.SubtitleAIReads.(subtitleAIAdminService)
		if !ok {
			return nil, NewProblem(TypeDependencyUnavailable, "Subtitle AI is unavailable.")
		}
		overview, err := svc.SubtitleAIAdminOverview(ctx, subtitleAIAdminRecentLimit)
		if errors.Is(err, ai.ErrAdminOverviewUnsupported) {
			return nil, NewProblem(TypeDependencyUnavailable, "Subtitle AI is unavailable.")
		}
		if err != nil {
			return nil, serviceProblem(err)
		}
		languages := make([]SubtitleAILanguageCount, 0, len(overview.Languages))
		for _, l := range overview.Languages {
			languages = append(languages, SubtitleAILanguageCount{Language: l.Language, Count: l.Count})
		}
		return &AdminSubtitleAIOverviewOutput{Body: AdminSubtitleAIOverview{
			Active:    projectAdminSubtitleAIJobs(overview.Active),
			Recent:    projectAdminSubtitleAIJobs(overview.Recent),
			Last24h:   projectSubtitleAIStatusCounts(overview.Last24h),
			Last7d:    projectSubtitleAIStatusCounts(overview.Last7d),
			AllTime:   projectSubtitleAIStatusCounts(overview.AllTime),
			Languages: languages,
		}}, nil
	})
}
