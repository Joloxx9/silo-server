package translation

import (
	"context"
	"fmt"
	"strings"

	"github.com/Silo-Server/silo-server/internal/ai/llm"
	aitranslate "github.com/Silo-Server/silo-server/internal/ai/translate"
	"github.com/Silo-Server/silo-server/internal/ai/usage"
)

// TranslateBio translates a person's biography into language. It runs for the
// viewer who opened the person, so it follows the on-view setting: both
// "button" and "auto" allow it, since a person page has no button. While
// translation is off it answers empty.
func (s *Service) TranslateBio(ctx context.Context, name, bio, language string) (string, error) {
	cfg, textConfig := s.translationConfig(ctx)
	if cfg.OnViewMode() == "off" {
		return "", nil
	}
	if textConfig != nil {
		ctx = llm.WithTextConfig(ctx, *textConfig)
	}
	target := aitranslate.LanguageDisplayName(language)
	out, err := aitranslate.Translate(usage.WithFeature(ctx, usage.FeatureMetadataTranslation), s.chat, aitranslate.Request{
		Segments:     []aitranslate.Segment{{ID: "bio", Text: bio}},
		SystemPrompt: bioSystemPrompt(name, target),
		TargetName:   target,
		EntryNoun:    "biographies",
		BatchSize:    1,
	}, nil)
	if err != nil {
		return "", err
	}
	text := strings.TrimSpace(out[0].Text)
	if text == "" {
		return "", errEmptyTranslation
	}
	return text, nil
}

func bioSystemPrompt(name, target string) string {
	return fmt.Sprintf(
		"You are a professional translator for a media catalog. Translate the biography of %q into %s. "+
			"Produce natural, idiomatic %s that preserves meaning, tone and paragraph breaks, keeps people's "+
			"names unchanged, gives film and series titles as they are known in %s or unchanged when unsure, "+
			"and adds no information that is not in the source. Return text already in %s unchanged. "+
			"You receive a JSON object whose keys are entry numbers and whose values are the source text. "+
			"Respond with ONLY a JSON object using the exact same keys, where each value is the translation "+
			"of that entry. Do not output anything except the JSON object.",
		name, target, target, target, target)
}
