package notifications

import (
	"fmt"
	"strings"
)

// emailText holds the user-visible copy of notification emails. The fork
// sends them in Polish (emailComposeOptions.Polish); the English copy stays
// upstream's.
type emailText struct{ polish bool }

// plForm picks the Polish plural form: 1, 2–4 (not 12–14), and the rest.
func plForm(n int, one, few, many string) string {
	if n == 1 {
		return one
	}
	if d, dd := n%10, n%100; d >= 2 && d <= 4 && (dd < 12 || dd > 14) {
		return few
	}
	return many
}

func (t emailText) count(n int, enOne, enMany, plOne, plFew, plMany string) string {
	if t.polish {
		return fmt.Sprintf("%d %s", n, plForm(n, plOne, plFew, plMany))
	}
	return countPart(n, enOne, enMany)
}

func (t emailText) episodes(n int) string {
	return t.count(n, "new episode", "new episodes", "nowy odcinek", "nowe odcinki", "nowych odcinków")
}

func (t emailText) requests(n int, fulfilled bool) string {
	if fulfilled {
		return t.count(n, "request ready", "requests ready", "gotowa prośba", "gotowe prośby", "gotowych próśb")
	}
	return t.count(n, "request update", "request updates", "aktualizacja prośby", "aktualizacje próśb", "aktualizacji próśb")
}

func (t emailText) others(n int, watchlist bool) string {
	if watchlist && t.polish {
		return t.count(n, "", "", "tytuł z watchlisty", "tytuły z watchlisty", "tytułów z watchlisty")
	}
	return t.count(n, "update", "updates", "aktualizacja", "aktualizacje", "aktualizacji")
}

func (t emailText) pick(en, pl string) string {
	if t.polish {
		return pl
	}
	return en
}

func (t emailText) genericEpisode() string { return t.pick(genericEpisodeTitle, "Nowy odcinek") }

func (t emailText) untitledSeries() string { return t.pick(untitledSeriesGroup, "Nowe odcinki") }

func (t emailText) digestSubject(summary string) string {
	return t.pick("Silo daily digest: ", "Silo – podsumowanie dnia: ") + summary
}

func (t emailText) episodeSubject(series, line string) string {
	subject := t.genericEpisode()
	if series != "" {
		subject += t.pick(" of ", " – ") + series
	}
	if line != "" {
		subject += ": " + line
	}
	return subject
}

func (t emailText) quoted(title string) string {
	if t.polish {
		return "„" + title + "”"
	}
	return title
}

func (t emailText) requestApproved(title string) string {
	if title != "" {
		return t.pick("Your request for "+title+" was approved", "Twoja prośba o "+t.quoted(title)+" została zatwierdzona")
	}
	return t.pick("Your media request was approved", "Twoja prośba została zatwierdzona")
}

func (t emailText) requestDeclined(title string) string {
	if title != "" {
		return t.pick("Your request for "+title+" was declined", "Twoja prośba o "+t.quoted(title)+" została odrzucona")
	}
	return t.pick("Your media request was declined", "Twoja prośba została odrzucona")
}

func (t emailText) available(title string) string {
	return t.pick(title+" is now available", "Już dostępne: "+title)
}

func (t emailText) followedAvailable() string {
	return t.pick(followedTitleAvailable, "Tytuł, który obserwujesz, jest już dostępny")
}

func (t emailText) requestAvailable() string {
	return t.pick("Your media request is now available", "Twoja prośba jest już dostępna")
}

func (t emailText) watchlistAvailable() string {
	return t.pick(watchlistTitleAvailable, "Tytuł z Twojej watchlisty jest już dostępny")
}

func (t emailText) webhookStopped() string {
	return t.pick("A webhook stopped working — open notification settings to fix it",
		"Webhook przestał działać — otwórz ustawienia powiadomień, żeby to naprawić")
}

func (t emailText) destinationStopped() string {
	return t.pick("A notification destination stopped working — open notification settings to fix it",
		"Miejsce docelowe powiadomień przestało działać — otwórz ustawienia powiadomień, żeby to naprawić")
}

func (t emailText) genericNotification() string {
	return t.pick(genericNotificationTitle, "Powiadomienie z Silo")
}

func (t emailText) requestsHeading(fulfilled bool) string {
	if fulfilled {
		return t.pick("Requests ready", "Gotowe prośby")
	}
	return t.pick("Request updates", "Aktualizacje próśb")
}

func (t emailText) othersHeading(watchlist bool) string {
	if watchlist && t.polish {
		return "Z Twojej watchlisty"
	}
	return t.pick("Other updates", "Inne powiadomienia")
}

func (t emailText) more(n int) string {
	if t.polish {
		return fmt.Sprintf("…i jeszcze %d w powiadomieniach Silo.", n)
	}
	return fmt.Sprintf("…and %d more in your Silo inbox.", n)
}

func (t emailText) intro(profile string, digest bool) string {
	if !t.polish {
		forProfile := ""
		if profile != "" {
			forProfile = " for " + profile
		}
		if digest {
			return fmt.Sprintf("Here's what's new%s since the last digest:", forProfile)
		}
		return fmt.Sprintf("New in your library%s:", forProfile)
	}
	forProfile := ""
	if profile != "" {
		forProfile = " dla profilu " + profile
	}
	if digest {
		return fmt.Sprintf("Oto, co nowego%s od ostatniego podsumowania:", forProfile)
	}
	return fmt.Sprintf("Nowości w bibliotece%s:", forProfile)
}

func (t emailText) subjectFor(profile string) string {
	if profile == "" {
		return ""
	}
	return t.pick(" (for "+profile+")", " (profil "+profile+")")
}

// settingsLabel is the footer's link text, replaced by a link in HTML.
func (t emailText) settingsLabel() string {
	return t.pick("Settings → Notifications", "Ustawienia → Powiadomienia")
}

func (t emailText) footer(profile string) string {
	if !t.polish {
		label := "this profile"
		if profile != "" {
			label = "the profile “" + profile + "”"
		}
		return fmt.Sprintf("You're receiving this because email notifications are enabled for"+
			" %s on your Silo account. Manage them in %s.", label, t.settingsLabel())
	}
	label := "ten profil"
	if profile != "" {
		label = "profil " + t.quoted(profile)
	}
	return fmt.Sprintf("Dostajesz tego e-maila, bo %s na Twoim koncie Silo ma włączone powiadomienia e-mail."+
		" Zmienisz to w: %s.", label, t.settingsLabel())
}

func (t emailText) unsubscribeText(url string) string {
	return t.pick(" To stop these emails, open: ", " Aby zrezygnować z tych e-maili, otwórz: ") + url
}

func (t emailText) unsubscribeLabel() string { return t.pick("Unsubscribe", "Wypisz się") }

// trimColon drops the intro's trailing colon for the HTML title.
func trimColon(s string) string { return strings.TrimSuffix(s, ":") }
