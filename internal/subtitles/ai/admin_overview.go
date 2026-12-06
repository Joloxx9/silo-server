package ai

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// AdminJob is one AI subtitle job with the catalog names an administrator
// needs to recognise it.
type AdminJob struct {
	Job
	// Title is the movie or series title; empty when the file is no longer
	// linked to a catalog item.
	Title string
	// EpisodeTitle, SeasonNumber and EpisodeNumber are set for episode files.
	EpisodeTitle  string
	SeasonNumber  *int
	EpisodeNumber *int
	// ContentID is the movie or series content ID, for linking to its page.
	ContentID string
	// RequestedByName is the requesting account's username.
	RequestedByName string
}

// AdminStatusCounts counts jobs per terminal or active status.
type AdminStatusCounts struct {
	Pending   int
	Running   int
	Completed int
	Failed    int
	Cancelled int
}

// AdminLanguageCount is the number of completed jobs for one target language.
type AdminLanguageCount struct {
	Language string
	Count    int
}

// AdminOverview is the server-wide view of AI subtitle work for the admin
// Tasks page.
type AdminOverview struct {
	Active    []AdminJob
	Recent    []AdminJob
	Last24h   AdminStatusCounts
	Last7d    AdminStatusCounts
	AllTime   AdminStatusCounts
	Languages []AdminLanguageCount
}

// adminOverviewReader is implemented by repositories that can read jobs
// across every media file.
type adminOverviewReader interface {
	AdminOverview(ctx context.Context, recentLimit int) (AdminOverview, error)
}

// ErrAdminOverviewUnsupported reports a repository without a server-wide read.
var ErrAdminOverviewUnsupported = errors.New("subtitle ai: admin overview unsupported")

// AdminOverview returns every active job, the most recent finished jobs and
// status counts across the whole server.
func (s *Service) AdminOverview(ctx context.Context, recentLimit int) (AdminOverview, error) {
	reader, ok := s.repo.(adminOverviewReader)
	if !ok {
		return AdminOverview{}, ErrAdminOverviewUnsupported
	}
	return reader.AdminOverview(ctx, recentLimit)
}

const adminJobSelect = `SELECT j.id, j.media_file_id, j.kind, j.source_index, j.source_language,
	j.target_language, j.engine, j.model, j.status, j.progress, j.progress_message,
	j.result_subtitle_id, j.error_message, j.created_at, j.updated_at,
	COALESCE(series.title, movie.title, ''),
	COALESCE(e.title, ''), e.season_number, e.episode_number,
	COALESCE(series.content_id, movie.content_id, ''),
	COALESCE(u.username, '')
	FROM public.subtitle_ai_jobs j
	LEFT JOIN public.media_files mf ON mf.id = j.media_file_id
	LEFT JOIN public.episodes e ON e.content_id = mf.episode_id
	LEFT JOIN public.media_items series ON series.content_id = e.series_id
	LEFT JOIN public.media_items movie ON movie.content_id = mf.content_id AND mf.episode_id IS NULL
	LEFT JOIN public.users u ON u.id = j.requested_by`

func (r *PgJobRepository) listAdminJobs(ctx context.Context, query string, args ...any) ([]AdminJob, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list admin subtitle ai jobs: %w", err)
	}
	defer rows.Close()
	jobs := []AdminJob{}
	for rows.Next() {
		var j AdminJob
		if err := rows.Scan(
			&j.ID, &j.MediaFileID, &j.Kind, &j.SourceIndex, &j.SourceLanguage,
			&j.TargetLanguage, &j.Engine, &j.Model, &j.Status, &j.Progress, &j.ProgressMessage,
			&j.ResultSubtitleID, &j.ErrorMessage, &j.CreatedAt, &j.UpdatedAt,
			&j.Title, &j.EpisodeTitle, &j.SeasonNumber, &j.EpisodeNumber,
			&j.ContentID, &j.RequestedByName,
		); err != nil {
			return nil, fmt.Errorf("scan admin subtitle ai job: %w", err)
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}

func (r *PgJobRepository) countAdminJobs(ctx context.Context, since *time.Time) (AdminStatusCounts, error) {
	var c AdminStatusCounts
	err := r.pool.QueryRow(ctx, `SELECT
		count(*) FILTER (WHERE status = 'pending'),
		count(*) FILTER (WHERE status = 'running'),
		count(*) FILTER (WHERE status = 'completed'),
		count(*) FILTER (WHERE status = 'failed'),
		count(*) FILTER (WHERE status = 'cancelled')
		FROM public.subtitle_ai_jobs
		WHERE $1::timestamptz IS NULL OR created_at >= $1`, since).
		Scan(&c.Pending, &c.Running, &c.Completed, &c.Failed, &c.Cancelled)
	if err != nil {
		return c, fmt.Errorf("count admin subtitle ai jobs: %w", err)
	}
	return c, nil
}

// AdminOverview implements adminOverviewReader.
func (r *PgJobRepository) AdminOverview(ctx context.Context, recentLimit int) (AdminOverview, error) {
	var out AdminOverview
	var err error
	out.Active, err = r.listAdminJobs(ctx, adminJobSelect+`
		WHERE j.status IN ('pending', 'running')
		ORDER BY j.created_at ASC LIMIT 200`)
	if err != nil {
		return out, err
	}
	out.Recent, err = r.listAdminJobs(ctx, adminJobSelect+`
		WHERE j.status NOT IN ('pending', 'running')
		ORDER BY j.updated_at DESC LIMIT $1`, recentLimit)
	if err != nil {
		return out, err
	}
	now := time.Now()
	day, week := now.Add(-24*time.Hour), now.Add(-7*24*time.Hour)
	if out.Last24h, err = r.countAdminJobs(ctx, &day); err != nil {
		return out, err
	}
	if out.Last7d, err = r.countAdminJobs(ctx, &week); err != nil {
		return out, err
	}
	if out.AllTime, err = r.countAdminJobs(ctx, nil); err != nil {
		return out, err
	}
	rows, err := r.pool.Query(ctx, `SELECT target_language, count(*)
		FROM public.subtitle_ai_jobs
		WHERE status = 'completed' AND target_language <> ''
		GROUP BY target_language ORDER BY count(*) DESC, target_language LIMIT 10`)
	if err != nil {
		return out, fmt.Errorf("count admin subtitle ai languages: %w", err)
	}
	defer rows.Close()
	out.Languages = []AdminLanguageCount{}
	for rows.Next() {
		var lc AdminLanguageCount
		if err := rows.Scan(&lc.Language, &lc.Count); err != nil {
			return out, fmt.Errorf("scan admin subtitle ai language: %w", err)
		}
		out.Languages = append(out.Languages, lc)
	}
	return out, rows.Err()
}
