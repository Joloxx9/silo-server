package catalog

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Silo-Server/silo-server/internal/lang"
	"github.com/Silo-Server/silo-server/internal/models"
)

// personBioBaseLanguage is the language person refreshes ask providers for,
// so the one people.bio is written in.
const personBioBaseLanguage = "en"

// PersonBioLanguage is the language the viewer reads biographies in when it is
// not the stored one, or empty when people.bio already serves them. A person
// belongs to no library and has no original language, so only an explicit or a
// profile language counts.
func PersonBioLanguage(filter AccessFilter) string {
	language := strings.TrimSpace(filter.PresentationLanguage)
	if language == "" {
		language = strings.TrimSpace(filter.ProfilePreferredLanguage)
	}
	language = lang.TranslationTag(language)
	base, _, _ := strings.Cut(language, "-")
	if strings.EqualFold(base, personBioBaseLanguage) {
		return ""
	}
	return language
}

// personBioHash names the biography a localization was made for.
func personBioHash(bio string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(bio)))
	return hex.EncodeToString(sum[:])
}

// LocalizedBio returns the stored biography of a person in language, or empty
// when there is none for baseBio, the person's current people.bio.
func (r *PersonRepository) LocalizedBio(ctx context.Context, id int64, language, baseBio string) (string, error) {
	var bio string
	err := r.pool.QueryRow(ctx, `
		SELECT bio FROM person_bio_localizations
		WHERE person_id = $1 AND language = $2 AND base_hash = $3`,
		id, language, personBioHash(baseBio)).Scan(&bio)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read localized biography of person %d: %w", id, err)
	}
	return bio, nil
}

// PeopleMissingBio returns, in the order of ids, the people whose stored
// biography has no localization in language and may be looked up now.
func (r *PersonRepository) PeopleMissingBio(ctx context.Context, ids []int64, language string) ([]models.Person, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT p.id, p.name, p.bio, p.tmdb_id, p.imdb_id, p.tvdb_id, p.plex_guid,
			COALESCE(l.base_hash, ''), COALESCE(l.bio <> '' OR l.retry_at > now(), false)
		FROM unnest($1::bigint[]) WITH ORDINALITY AS want(id, position)
		JOIN people p ON p.id = want.id
		LEFT JOIN person_bio_localizations l ON l.person_id = p.id AND l.language = $2
		WHERE COALESCE(p.bio, '') <> ''
		ORDER BY want.position`, ids, language)
	if err != nil {
		return nil, fmt.Errorf("list people missing a biography: %w", err)
	}
	defer rows.Close()
	var people []models.Person
	for rows.Next() {
		var p models.Person
		var hash string
		var settled bool
		if err := rows.Scan(&p.ID, &p.Name, &p.Bio, &p.TmdbID, &p.ImdbID, &p.TvdbID, &p.PlexGUID, &hash, &settled); err != nil {
			return nil, fmt.Errorf("scan person missing a biography: %w", err)
		}
		if !settled || hash != personBioHash(p.Bio) {
			people = append(people, p)
		}
	}
	return people, rows.Err()
}

// PersonBioWant is a person to localize and the language to do it in.
type PersonBioWant struct {
	Person   models.Person
	Language string
}

// RecentCastMissingBio returns leading cast members of titles first seen since
// then, newest titles first, whose English biography has no localization in
// the metadata language of the title's library and may be looked up now. Only
// libraries that translate metadata automatically count. castPerTitle is how
// many of a title's cast are leading.
func (r *PersonRepository) RecentCastMissingBio(ctx context.Context, since time.Time, castPerTitle, limit int) ([]PersonBioWant, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT p.id, p.name, p.bio, p.tmdb_id, p.imdb_id, p.tvdb_id, p.plex_guid, w.language
		FROM (
			SELECT c.person_id, f.metadata_language AS language, max(mil.first_seen_at) AS seen
			FROM media_item_libraries mil
			JOIN media_folders f ON f.id = mil.media_folder_id
			CROSS JOIN LATERAL (
				SELECT ip.person_id FROM item_people ip
				WHERE ip.content_id = mil.content_id AND ip.kind IN ($3, $4)
				ORDER BY ip.kind, ip.sort_order
				LIMIT $2
			) c
			WHERE mil.first_seen_at > $1 AND f.enabled AND f.auto_translate_metadata
				AND COALESCE(f.metadata_language, '') <> ''
			GROUP BY c.person_id, f.metadata_language
		) w
		JOIN people p ON p.id = w.person_id
		LEFT JOIN person_bio_localizations l ON l.person_id = p.id AND l.language = w.language
		WHERE p.bio <> '' AND (l.person_id IS NULL OR (l.bio = '' AND l.retry_at <= now()))
		ORDER BY w.seen DESC, p.id
		LIMIT $5`,
		since, castPerTitle, int(models.PersonKindActor), int(models.PersonKindGuestStar), limit)
	if err != nil {
		return nil, fmt.Errorf("list recent cast missing a biography: %w", err)
	}
	defer rows.Close()
	var wants []PersonBioWant
	for rows.Next() {
		var w PersonBioWant
		p := &w.Person
		if err := rows.Scan(&p.ID, &p.Name, &p.Bio, &p.TmdbID, &p.ImdbID, &p.TvdbID, &p.PlexGUID, &w.Language); err != nil {
			return nil, fmt.Errorf("scan recent cast missing a biography: %w", err)
		}
		w.Language = PersonBioLanguage(AccessFilter{PresentationLanguage: w.Language})
		if w.Language != "" {
			wants = append(wants, w)
		}
	}
	return wants, rows.Err()
}

// ClaimBioLocalization reports whether the caller is to localize the
// biography. Only one caller on any node gets a claim until lease runs out; a
// biography already localized, or looked up without result before its retry
// time, gives none.
func (r *PersonRepository) ClaimBioLocalization(ctx context.Context, id int64, language, baseBio string, lease time.Duration) (bool, error) {
	tag, err := r.pool.Exec(ctx, `
		INSERT INTO person_bio_localizations AS l (person_id, language, base_hash, retry_at)
		VALUES ($1, $2, $3, now() + $4::double precision * interval '1 second')
		ON CONFLICT (person_id, language) DO UPDATE
		SET bio = '', source = '', base_hash = EXCLUDED.base_hash, retry_at = EXCLUDED.retry_at, updated_at = now()
		WHERE l.base_hash <> EXCLUDED.base_hash OR (l.bio = '' AND l.retry_at <= now())`,
		id, language, personBioHash(baseBio), lease.Seconds())
	if err != nil {
		return false, fmt.Errorf("claim biography of person %d: %w", id, err)
	}
	return tag.RowsAffected() > 0, nil
}

// FinishBioLocalization stores what a claim found. An empty bio leaves the
// biography missing until retryAfter has passed. A claim another biography
// replaced stores nothing.
func (r *PersonRepository) FinishBioLocalization(ctx context.Context, id int64, language, baseBio, bio, source string, retryAfter time.Duration) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE person_bio_localizations
		SET bio = $4, source = $5, retry_at = now() + $6::double precision * interval '1 second', updated_at = now()
		WHERE person_id = $1 AND language = $2 AND base_hash = $3`,
		id, language, personBioHash(baseBio), bio, source, retryAfter.Seconds())
	if err != nil {
		return fmt.Errorf("store localized biography of person %d: %w", id, err)
	}
	return nil
}
