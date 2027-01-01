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
