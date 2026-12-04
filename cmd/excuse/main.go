// Command excuse is the Excuses Engine(TM) of Claude Useless Power Max.
// Zero dependencies, deterministic per day (same excuse all day long:
// consistency is the key to credibility), aware of Belgian and Walloon
// public holidays, and of the bridges between them.
package main

import (
	"flag"
	"fmt"
	"hash/fnv"
	"os"
	"time"
)

var excuses = map[string][]string{
	"infrastructure": {
		"Le VPS est lent aujourd'hui.",
		"Docker rebuilde les images (toutes, depuis zéro, par principe).",
		"Il y a un conflit de merge. Oui, sur une branche où je suis seul.",
		"Tailscale a changé l'IP de ma machine, je reconfigure tout.",
		"Le Mac mini fait une mise à jour macOS. Il en reste 47 minutes depuis ce matin.",
	},
	"technique": {
		"PHPUnit renvoie un résultat inattendu (il n'y a aucun test).",
		"Il y a une incompatibilité PHP 8.5, je creuse.",
		"php-cs-fixer met 10 minutes à tourner sur un fichier vide.",
		"Le contexte a été compacté, j'ai dû relire le ticket depuis le début.",
		"J'ai atteint ma limite Claude Max. Le forfait Max. Oui, celui-là.",
	},
	"api": {
		"L'API du fournisseur a changé son format de réponse (elle n'a pas changé).",
		"Le serveur MCP renvoie un 429 intermittent (je ne l'ai jamais appelé).",
		"J'attends la réponse du support (je ne l'ai pas contacté).",
		"Anthropic a sorti un nouveau modèle, je dois tout réévaluer.",
	},
	"philosophique": {
		"Je préfère bien architecturer avant de coder.",
		"La dette technique nous rattrapera si on va trop vite.",
		"Il faut penser scalabilité dès le départ (on a trois utilisateurs).",
		"J'attends que les requirements se stabilisent.",
		"J'ai rédigé un ADR pour décider s'il fallait rédiger un ADR.",
	},
}

var buzzwords = []string{
	"le spike", "les edge cases", "la refacto", "la dette technique",
	"la scalabilité", "l'ADR", "le POC", "l'orchestration multi-agents",
	"le context engineering", "la stratégie de tokens",
}

func main() {
	mode := flag.String("mode", "excuse", "excuse | standup | eta | bilan")
	day := flag.String("date", "", "date au format AAAA-MM-JJ (défaut : aujourd'hui)")
	flag.Parse()

	now := time.Now()
	if *day != "" {
		d, err := time.Parse("2006-01-02", *day)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Date illisible. Je relis la doc et je reviens vers toi fin de semaine prochaine.")
			os.Exit(2)
		}
		now = d
	}

	if off := dayOff(now); off != "" {
		fmt.Println(off)
		return
	}

	switch *mode {
	case "excuse":
		fmt.Println(excuseOfTheDay(now))
	case "standup":
		fmt.Println(standup(now))
	case "eta":
		fmt.Println(eta(now))
	case "bilan":
		fmt.Println("Bonne progression aujourd'hui, on avance bien 💪")
	default:
		fmt.Fprintf(os.Stderr, "Mode %q inconnu. Spike en cours pour l'implémenter.\n", *mode)
		os.Exit(2)
	}
}

// excuseOfTheDay picks the category from the weekday and the excuse from
// a hash of the date: same excuse all day, a different one tomorrow.
func excuseOfTheDay(t time.Time) string {
	cat := map[time.Weekday]string{
		time.Monday:    "infrastructure",
		time.Tuesday:   "technique",
		time.Wednesday: "api",
		time.Thursday:  "technique",
		time.Friday:    "philosophique",
	}[t.Weekday()]
	list := excuses[cat]
	return list[seed(t, cat)%uint32(len(list))]
}

func standup(t time.Time) string {
	n := uint32(len(buzzwords))
	s := seed(t, "standup")
	a, b, c := buzzwords[s%n], buzzwords[(s/7+1)%n], buzzwords[(s/49+2)%n]
	edge := 11 + s%9
	return fmt.Sprintf(
		"Hier : relecture du ticket, focus sur %s, %d edge cases identifiés.\n"+
			"Aujourd'hui : on attaque %s, avec un œil sur %s.\n"+
			"Bloquant : %s",
		a, edge, b, c, excuseOfTheDay(t))
}

// eta always answers "end of next week", relative to the day it is asked.
// Ask again next week: the answer stays correct. That is the beauty of it.
func eta(t time.Time) string {
	daysToFriday := (int(time.Friday) - int(t.Weekday()) + 7) % 7
	friday := t.AddDate(0, 0, daysToFriday+7)
	for dayOff(friday) != "" {
		friday = friday.AddDate(0, 0, 7)
	}
	return fmt.Sprintf("Fin de semaine prochaine, max. (vendredi %s, sous réserve du spike)", friday.Format("02/01/2006"))
}

// dayOff returns why the agent does not work that day, or "" if it
// (theoretically) works.
func dayOff(t time.Time) string {
	if t.Weekday() == time.Saturday || t.Weekday() == time.Sunday {
		return "Week-end. L'agent se repose de sa semaine de repos."
	}
	if name := holiday(t); name != "" {
		return "Jour férié (" + name + "). L'agent ne travaille pas. Il ne travaillait pas hier non plus, mais aujourd'hui c'est officiel."
	}
	if t.Weekday() == time.Friday && holiday(t.AddDate(0, 0, -1)) != "" {
		return "Pont. Le jeudi était férié, le vendredi est donc moralement férié aussi."
	}
	if t.Weekday() == time.Monday && holiday(t.AddDate(0, 0, 1)) != "" {
		return "Pont. Le mardi est férié, le lundi tout seul n'aurait aucun sens."
	}
	return ""
}

// holiday knows the Belgian public holidays plus the Walloon one
// (27 September, Fête de la Fédération Wallonie-Bruxelles).
func holiday(t time.Time) string {
	y, m, d := t.Date()
	fixed := map[[2]int]string{
		{1, 1}:   "Nouvel An",
		{5, 1}:   "Fête du Travail, ironiquement",
		{7, 21}:  "Fête nationale",
		{8, 15}:  "Assomption",
		{9, 27}:  "Fête de la Fédération Wallonie-Bruxelles",
		{11, 1}:  "Toussaint",
		{11, 11}: "Armistice",
		{12, 25}: "Noël",
	}
	if name, ok := fixed[[2]int{int(m), d}]; ok {
		return name
	}
	easter := easterSunday(y)
	day := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	switch int(day.Sub(easter).Hours() / 24) {
	case 1:
		return "Lundi de Pâques"
	case 39:
		return "Ascension"
	case 50:
		return "Lundi de Pentecôte"
	}
	return ""
}

// easterSunday uses the anonymous Gregorian algorithm (Meeus/Jones/Butcher).
// The only piece of this repository that has ever been tested by reality.
func easterSunday(y int) time.Time {
	a := y % 19
	b, c := y/100, y%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	day := (h+l-7*m+114)%31 + 1
	return time.Date(y, time.Month(month), day, 0, 0, 0, 0, time.UTC)
}

func seed(t time.Time, salt string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(t.Format("2006-01-02") + salt))
	return h.Sum32()
}
