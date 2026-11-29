package catalog

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Silo-Server/silo-server/internal/contentid"
)

// PlainVideoLinker gives every file of a plain-videos library its own movie
// item. The item is unmatched and marked intentionally unmatched, so no
// matcher, refresh or retry ever asks a metadata provider about it, and it
// stays playable with the title derived from its file name.
type PlainVideoLinker struct {
	pool *pgxpool.Pool
}

// NewPlainVideoLinker returns a linker over pool.
func NewPlainVideoLinker(pool *pgxpool.Pool) *PlainVideoLinker {
	return &PlainVideoLinker{pool: pool}
}

// plainVideoContentID derives the item id from the file path. The namespace
// prefix keeps it apart from the local ids the normal matcher derives from a
// root path, so turning the setting on never reuses one of those items.
func plainVideoContentID(filePath string) string {
	return contentid.ForLocal("plain-video\x00" + filePath)
}

type plainVideoFile struct {
	id        int
	path      string
	contentID string
}

// LinkPlainVideos links every present primary file of the folder under
// scopePath ("" is the whole library) to its own item and adds the item to
// the library. A whole-library pass also drops memberships of items that no
// longer own a file in the library, such as those the normal matcher made
// before the setting was turned on. It returns the number of files it linked
// to a different item than before.
func (l *PlainVideoLinker) LinkPlainVideos(ctx context.Context, folderID int, scopePath string) (int, error) {
	if l == nil || l.pool == nil {
		return 0, fmt.Errorf("plain video linker is not configured")
	}
	scopePath = strings.TrimRight(strings.TrimSpace(scopePath), "/")
	rows, err := l.pool.Query(ctx, `
		SELECT id, file_path, COALESCE(content_id, '')
		FROM media_files
		WHERE media_folder_id = $1
		  AND extra_id IS NULL
		  AND missing_since IS NULL
		  AND ($2 = '' OR file_path = $2 OR strpos(file_path, $2 || '/') = 1)
		ORDER BY id`, folderID, scopePath)
	if err != nil {
		return 0, fmt.Errorf("listing plain video files: %w", err)
	}
	var files []plainVideoFile
	for rows.Next() {
		var f plainVideoFile
		if err := rows.Scan(&f.id, &f.path, &f.contentID); err != nil {
			rows.Close()
			return 0, fmt.Errorf("scanning plain video file: %w", err)
		}
		files = append(files, f)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("listing plain video files: %w", err)
	}

	linked := 0
	for _, f := range files {
		changed, err := l.linkFile(ctx, folderID, f)
		if err != nil {
			return linked, err
		}
		if changed {
			linked++
		}
	}

	if scopePath == "" {
		if _, err := l.pool.Exec(ctx, `
			DELETE FROM media_item_libraries mil
			WHERE mil.media_folder_id = $1
			  AND NOT EXISTS (
				SELECT 1 FROM media_files mf
				WHERE mf.media_folder_id = $1 AND mf.content_id = mil.content_id
			  )`, folderID); err != nil {
			return linked, fmt.Errorf("dropping stale plain video memberships: %w", err)
		}
	}
	return linked, nil
}

func (l *PlainVideoLinker) linkFile(ctx context.Context, folderID int, f plainVideoFile) (bool, error) {
	id := plainVideoContentID(f.path)
	tx, err := l.pool.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("begin plain video link: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// An admin may still match one by hand; a matched item is left alone.
	if _, err := tx.Exec(ctx, `
		INSERT INTO media_items (content_id, type, title, year, status, match_ignored_at)
		VALUES ($1, 'movie', $2, 0, 'unmatched', NOW())
		ON CONFLICT (content_id) DO UPDATE
		SET match_ignored_at = COALESCE(media_items.match_ignored_at, NOW())
		WHERE media_items.status <> 'matched'`, id, PlainVideoTitle(f.path)); err != nil {
		return false, fmt.Errorf("creating plain video item for file %d: %w", f.id, err)
	}
	changed := false
	if f.contentID != id {
		// The path fence skips a row a concurrent scan moved meanwhile; the
		// next scan links it at its new path.
		tag, err := tx.Exec(ctx, `
			UPDATE media_files
			SET content_id = $1, episode_id = NULL, updated_at = NOW()
			WHERE id = $2 AND file_path = $3`, id, f.id, f.path)
		if err != nil {
			return false, fmt.Errorf("linking plain video file %d: %w", f.id, err)
		}
		changed = tag.RowsAffected() == 1
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO media_item_libraries (content_id, media_folder_id, first_seen_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (content_id, media_folder_id) DO NOTHING`, id, folderID); err != nil {
		return false, fmt.Errorf("adding plain video item to library: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("commit plain video link: %w", err)
	}
	return changed, nil
}

var (
	plainVideoLeadingTagRe = regexp.MustCompile(`^(\s*\[[^\]]*\])+`)
	plainVideoSeparatorRe  = regexp.MustCompile(`[._]+`)
	plainVideoSpaceRe      = regexp.MustCompile(`\s+`)
	// plainVideoReleaseTagRe marks where release details start in a name.
	plainVideoReleaseTagRe = regexp.MustCompile(`(?i)^(\d{3,4}p|4k|uhd|web|webdl|web-dl|webrip|hdtv|hdrip|bluray|blu-ray|brrip|bdrip|dvdrip|x26[45]|h26[45]|hevc|avc|aac|ac3|ddp?5|remux)$`)
)

// PlainVideoTitle derives a display title from a file name: release tags in
// square brackets and everything from the first quality or source tag on are
// dropped, and dots and underscores become spaces. A name without a word of
// three letters (S17E17, 20261128_223000) is prefixed with its folder name,
// so it still says what it is.
func PlainVideoTitle(filePath string) string {
	base := filepath.Base(filePath)
	title := cleanPlainVideoName(strings.TrimSuffix(base, filepath.Ext(base)))
	if !hasPlainVideoWord(title) {
		if folder := cleanPlainVideoName(filepath.Base(filepath.Dir(filePath))); folder != "" && folder != "." && folder != "/" {
			title = strings.TrimSpace(folder + " " + title)
		}
	}
	if title == "" {
		return base
	}
	return title
}

func cleanPlainVideoName(name string) string {
	name = plainVideoLeadingTagRe.ReplaceAllString(name, "")
	name = plainVideoSeparatorRe.ReplaceAllString(name, " ")
	words := strings.Fields(plainVideoSpaceRe.ReplaceAllString(name, " "))
	kept := words[:0]
	for i, word := range words {
		// The first word always stays, so a name that is only a tag keeps it.
		if i > 0 && plainVideoReleaseTagRe.MatchString(strings.Trim(word, "[]()-")) {
			break
		}
		kept = append(kept, word)
	}
	return strings.TrimSpace(strings.Join(kept, " "))
}

func hasPlainVideoWord(title string) bool {
	run := 0
	for _, r := range title {
		if unicode.IsLetter(r) {
			run++
			if run >= 3 {
				return true
			}
			continue
		}
		run = 0
	}
	return false
}
