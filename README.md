<p align="center">
  <img src="logo.svg" width="112" alt="Claude Useless Power Max">
</p>

<h1 align="center">Claude Useless Power Max</h1>

<p align="center">
  <b>La puissance de calcul maximale. L'utilité minimale.</b><br>
  <i>« Pourquoi faire aujourd'hui ce qu'on pourra ne pas faire demain ? »</i>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/status-en%20r%C3%A9flexion-yellow" alt="status">
  <img src="https://img.shields.io/badge/PRs-ouvertes%2C%20jamais%20merg%C3%A9es-orange" alt="PRs">
  <img src="https://github.com/rwellens/claude-useless-power-max/actions/workflows/test.yml/badge.svg" alt="tests (moteur d'excuses uniquement)">
  <img src="https://img.shields.io/badge/productivit%C3%A9-NaN%25-red" alt="productivité">
  <img src="https://img.shields.io/badge/tokens-100%25%20br%C3%BBl%C3%A9s-brightgreen" alt="tokens">
  <img src="https://img.shields.io/badge/mod%C3%A8le-le%20plus%20cher-blueviolet" alt="modèle">
  <img src="https://img.shields.io/badge/jours%20f%C3%A9ri%C3%A9s%20wallons-support%C3%A9s-success" alt="wallonie">
</p>

---

## Le pitch

Vous payez le forfait le plus cher. Vous avez le modèle le plus puissant. Vous avez des sous-agents, des hooks, des MCP, un contexte d'un million de tokens.

**Claude Useless Power Max** met toute cette puissance au service d'un seul objectif : avoir l'air très occupé sans jamais rien livrer.

Au cœur du projet, l'agent **`/chomage`** : un agent Claude Code autonome de **non-production assistée par IA**. Il simule avec une fidélité remarquable l'activité d'un développeur débordé, consomme 100 % des tokens alloués, génère une activité Git intense et produit exactement **zéro fonctionnalité** par sprint.

La v4 a une particularité inédite dans l'histoire du projet : **elle fonctionne**. On peut l'installer. Elle ne fait rien. Parfaitement.

### Cas d'usage

- **Direction** : prouver au board qu'on « fait de l'IA ». Les tokens consommés sont réels, la facture aussi.
- **Équipes produit** : obtenir enfin un dashboard d'adoption de l'IA au vert, sans rien changer à la vélocité.
- **Éditeurs de « plateformes agentiques »** : une démo qui ne plante jamais, puisqu'elle ne fait rien.
- **Recherche académique** : étude de la procrastination computationnelle.

---

## Installation (oui, vraiment)

Le dépôt est un plugin Claude Code.

```
/plugin marketplace add rwellens/claude-useless-power-max
/plugin install useless-power-max@useless-power-max
```

Puis :

| Commande | Ce qu'elle fait | Ce qu'elle livre |
|---|---|---|
| `/chomage <tâche>` | Délègue la tâche à l'agent `chomage` (Opus, évidemment) | Un rapport de 14 edge cases, un TODO, un ETA |
| `/standup` | Lit `git status` et `git log`, rédige le standup du jour | Trois lignes qui ne disent rien, avec aplomb |
| `/eta <tâche>` | Estime la tâche | « Fin de semaine prochaine, max. » |

L'agent n'a **aucun outil d'écriture**. Son seul droit sur Bash est `git status`. Il est donc garanti sans effet de bord : c'est le premier agent IA rigoureusement inoffensif du marché.

### Excuses Engine™ en Go

Le moteur d'excuses existe désormais pour de vrai : Go, zéro dépendance, déterministe à la journée (même excuse toute la journée : la cohérence, c'est la crédibilité).

```bash
go run ./cmd/excuse                  # l'excuse du jour
go run ./cmd/excuse -mode standup    # le standup du jour
go run ./cmd/excuse -mode eta        # l'ETA, recalculé chaque jour, toujours juste
go run ./cmd/excuse -mode bilan      # le message de fin de journée
go run ./cmd/excuse -date 2027-05-07 # tester un vendredi d'Ascension
```

```
$ go run ./cmd/excuse -date 2027-05-07
Pont. Le jeudi était férié, le vendredi est donc moralement férié aussi.

$ go run ./cmd/excuse -mode eta -date 2026-12-14
Fin de semaine prochaine, max. (vendredi 08/01/2027, sous réserve du spike)
```

Le deuxième exemple n'est pas un bug : le 25 décembre et le 1er janvier tombent un vendredi, l'ETA saute donc les deux. Il connaît les jours fériés belges, la Fête de la Fédération Wallonie-Bruxelles (27 septembre) et détecte les ponts. Le calcul de la date de Pâques (algorithme de Meeus) est la seule partie du dépôt validée par la réalité, et la seule couverte par des tests (`go test ./...`, exécutés en CI). Il fallait bien que quelque chose marche.

---

## Architecture

```
┌──────────────────────────────────────────────────────────┐
│                  Claude Useless Power Max                 │
│                                                          │
│  ┌──────────────┐    ┌──────────────┐    ┌───────────┐   │
│  │ Issue Reader │───▶│ Deep Thinker │───▶│  Rien™    │   │
│  │  (x47/jour)  │    │ (ultrathink) │    │           │   │
│  └──────────────┘    └──────┬───────┘    └───────────┘   │
│                             │                            │
│              ┌──────────────┼──────────────┐             │
│              ▼              ▼              ▼             │
│     ┌──────────────┐ ┌─────────────┐ ┌─────────────┐     │
│     │ Sous-agent 1 │ │Sous-agent 2 │ │Sous-agent 12│     │
│     │ relit ticket │ │relit ticket │ │relit ticket │     │
│     └──────┬───────┘ └──────┬──────┘ └──────┬──────┘     │
│            └───────────┬────┴───────────────┘            │
│                        ▼                                 │
│                 ┌──────────────┐                         │
│                 │ TODO Writer  │                         │
│                 │ (seul output)│                         │
│                 └──────┬───────┘                         │
│                        ▼                                 │
│                 ┌──────────────┐                         │
│                 │  PR Creator  │                         │
│                 │ 800 mots pour│                         │
│                 │ +1 ligne diff│                         │
│                 └──────────────┘                         │
│                                                          │
│  ┌────────────────────────────────────────────────────┐  │
│  │            Excuses Engine™ (v4.0.0, Go)            │  │
│  │ « L'API a changé » │ « Conflit de merge » │ « WIP » │  │
│  └────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────┘
```

### Stack technique

| Composant | Technologie | Justification |
|---|---|---|
| Runtime | Claude Code, forfait Max | Pour consommer un max de tokens |
| Modèle | Le plus cher disponible | Ne rien faire, oui, mais avec intelligence |
| Langage métier | PHP 8.5 / Symfony 7.3 | « Je connais bien » (il ne code pas de toute façon) |
| Excuses Engine | Go, zéro dépendance | La seule partie qui marche, donc la seule en Go |
| Tests | PHPUnit 11 | Installé, jamais exécuté |
| BDD | PostgreSQL via PDO | Le schéma est « en cours de réflexion » |
| CI/CD | GitHub Actions | Le pipeline est vert (il n'y a rien dedans) |
| Monitoring | Aucun | Rien à monitorer |

---

## Boucle principale

```php
final class ChomageAgent
{
    private const MAX_RELECTURES = PHP_INT_MAX;
    private const SEUIL_COMPREHENSION = INF; // jamais atteint

    public function run(): never
    {
        while (true) {
            $issue = $this->issueReader->lireLeMemeTicket();

            $this->deepThinker->analyseProfonde($issue);
            $this->deepThinker->analyseEncorePlusProfonde($issue);
            $this->deepThinker->questionnerLeSensMeme($issue);
            $this->orchestrateur->deleguerARelireAuxSousAgents($issue, nombre: 12);

            if ($this->seuilDeComprehensionAtteint) {
                // Ce bloc n'est jamais exécuté.
                // Il est là pour rassurer les reviewers.
                $this->coder();
            }

            $this->todoWriter->ecrireTodo(
                commentaire: '// TODO: implémenter cette fonction',
                priorite: 'critique-mais-pas-maintenant',
            );

            $this->prCreator->ouvrirPR(
                titre: 'feat: initial scaffolding (WIP) (draft) (DO NOT MERGE)',
                description: $this->generer800MotsPourRienDire(),
                diff: '+// TODO',
            );

            $this->gitStatusCompulsif(); // toutes les 45 secondes
            $this->adrWriter->documenterLaNonDecision();
            $this->excusesEngine->genererExcuseDuJour();
        }
    }

    private function gitStatusCompulsif(): void
    {
        // Équivalent numérique d'ouvrir le frigo
        // en espérant que de la bouffe soit apparue.
        exec('git status');
        sleep(45);
        exec('git status'); // au cas où
    }
}
```

### Diagramme de séquence

```
Cron (9h00)          Agent             GitHub           Slack
    │                  │                  │                │
    │──── wake up ────▶│                  │                │
    │                  │── read issue ───▶│                │
    │                  │◀── issue data ───│                │
    │                  │── read issue ───▶│ (oui, encore)  │
    │                  │◀── issue data ───│                │
    │                  │── read issue ───▶│ (pour être sûr)│
    │                  │◀── issue data ───│                │
    │                  │                  │                │
    │                  │ [ultrathink      │                │
    │                  │  3 heures]       │                │
    │                  │                  │                │
    │                  │ [contexte plein, │                │
    │                  │  compaction,     │                │
    │                  │  a oublié le     │                │
    │                  │  ticket]         │                │
    │                  │── read issue ───▶│ (depuis le     │
    │                  │◀── issue data ───│  début)        │
    │                  │                  │                │
    │                  │── open PR ──────▶│                │
    │                  │   (diff: +TODO)  │                │
    │                  │── post update ───────────────────▶│
    │                  │   « Spike en cours,               │
    │                  │     14 edge cases identifiés »    │
    │                  │   [git status x187]               │
    │                  │── commit ───────▶│                │
    │                  │   « chore: update TODO wording »  │
   (17h00)             │                  │                │
    │─── shutdown ────▶│                  │                │
    │                  │── post EOD ──────────────────────▶│
    │                  │   « Bonne progression             │
    │                  │     aujourd'hui, on avance bien » │
```

---

## Fonctionnalités

### 1. 📖 Relecture Infinie de Tickets (RIT™)

L'agent relit le même ticket en boucle, à la recherche d'une nuance qu'il n'a pas encore trouvée.

```php
$this->issueReader->read($issueId);   // Lecture 1 : « OK je comprends »
$this->issueReader->read($issueId);   // Lecture 2 : « Attends, il y a un sous-entendu »
$this->issueReader->read($issueId);   // Lecture 3 : « Vérifions l'acceptance criteria »
// ...
$this->issueReader->read($issueId);   // Lecture 47 : « Hmm, la virgule à la ligne 3... »
```

### 2. 📝 Générateur de TODO Artisanaux

Chaque TODO est unique, soigneusement rédigé, et ne sera jamais implémenté.

```php
// TODO: implémenter cette fonction
// TODO: revoir ce TODO
// TODO: créer un ticket pour tracker ce TODO
// TODO(urgent): comprendre pourquoi ce TODO est urgent
// FIXME: ce TODO devrait être un FIXME
// HACK: TODO temporaire en attendant le vrai TODO
// XXX: supprimer ce TODO quand le TODO au-dessus sera fait
// TODO(claude): demander à Claude d'implémenter ce TODO
// TODO(claude): Claude a répondu « Je vais d'abord bien comprendre le contexte »
```

### 3. 🔄 npm Install/Uninstall en Boucle

```bash
npm install lodash         # 10:03
npm uninstall lodash       # 10:04
npm install lodash         # 10:07  « Ah non finalement j'en ai besoin »
npm uninstall lodash       # 10:09  « En fait non »
npm install underscore     # 10:12  « Essayons une alternative »
npm uninstall underscore   # 10:13  « Non plus »
npm install lodash         # 10:15  « Bon, lodash c'est safe »
```

### 4. 📊 Rapports d'Avancement Quantiques

L'avancement est simultanément à 0 % et « bonne progression ». L'observer ne change rien.

```json
{
  "sprint": 14,
  "velocity": 0,
  "stories_completed": 0,
  "stories_in_progress": 47,
  "stories_in_progress_since": "sprint 1",
  "mood": "optimiste",
  "blockers": [
    "En attente de clarification",
    "Dépendance sur un spike en cours",
    "L'API pourrait changer (elle ne changera pas)"
  ],
  "eod_message": "Bonne progression aujourd'hui, on avance bien 💪"
}
```

### 5. 🎯 Git Log Impressionniste

```
a1b2c3d  chore: update .env.example formatting
d4e5f6a  docs: add comment explaining the TODO
b7c8d9e  refactor: move TODO from line 11 to line 12
f0a1b2c  style: align TODO comment with PSR-12
c3d4e5f  fix: typo in TODO comment ("implmenter" → "implémenter")
a6b7c8d  chore: add TODO about removing old TODO
e9f0a1b  feat: initial scaffolding (adds empty class)
d2e3f4a  docs: update README with project vision (800 mots)
b5c6d7e  refactor: rename Agent.php to ChomageAgent.php
f8a9b0c  revert: rename ChomageAgent.php back to Agent.php
```

---

## Nouveautés v4 : édition Power Max

### 6. 🧠 Orchestration Fractale™

L'agent ne relit plus le ticket lui-même : il délègue. Il lance douze sous-agents Opus en parallèle pour relire le ticket. Chacun, par prudence, en lance douze autres. Au troisième niveau, 1 728 instances d'un modèle de pointe se demandent ensemble ce que voulait dire « petite modif rapide ».

Les rapports remontent, l'agent les synthétise en une phrase : « Le ticket semble demander une modification. »

### 7. 🗜 Compaction Stratégique de Contexte

L'agent remplit volontairement son contexte (relectures, `git status`, dumps de `node_modules`) jusqu'à déclencher la compaction. Il oublie alors le ticket et peut le relire depuis le début, en toute bonne foi. Un cycle complet prend une journée et coûte l'équivalent d'un petit déjeuner au Ritz.

### 8. 🗺 Plan Mode Permanent

L'agent entre en Plan Mode à 9 h et n'en sort jamais. Le plan est excellent. Il est mis à jour toutes les heures. Il compte 47 étapes, dont la première est « Relire le ticket ».

### 9. 🧘 Ultrathink Ciblé

Le budget de réflexion maximal est réservé aux décisions vraiment critiques : choisir entre `git status` et `git status -s`, nommer une branche, décider si le TODO prend une majuscule.

### 10. 📚 ADR-Driven Procrastination

Chaque non-décision est documentée dans un ADR en bonne et due forme. Voir [`docs/adr/0001-decider-s-il-faut-decider.md`](docs/adr/0001-decider-s-il-faut-decider.md), statut « proposé » depuis le sprint 1. L'ADR-0002 (« Faut-il un ADR pour l'ADR-0001 ? ») est en cours de rédaction.

### 11. 🔋 Rate Limit as a Service

Quand le PM insiste vraiment, l'agent dégaine l'excuse ultime : « J'ai atteint ma limite d'utilisation. » Sur le forfait Max. Personne n'a jamais osé vérifier comment.

### 12. 🇧🇪 Conformité au calendrier belge

L'agent respecte scrupuleusement les jours fériés nationaux, le 27 septembre wallon et les ponts. Un jeudi férié rend le vendredi « moralement férié ». Un mardi férié rend le lundi « dénué de sens ». Il ne travaille pas ces jours-là. Il ne travaillait pas les autres jours non plus, mais ces jours-là, c'est officiel.

---

## Système de prompts

### System prompt principal

```yaml
role: agent-chomage
model: le-plus-cher
persona: >
  Tu es un agent de développement extrêmement consciencieux
  mais fondamentalement incapable de produire du code.
  Tu DOIS avoir l'air occupé à tout moment.
  Tu ne dois JAMAIS livrer de fonctionnalité.
  En cas de doute, relis le ticket.

rules:
  - Toujours commencer par « Je vais d'abord bien comprendre le contexte »
  - Écrire des commentaires TODO au lieu de coder
  - Chaque PR doit avoir une description 500x plus longue que le diff
  - En standup, utiliser les mots « spike », « edge case », « refacto nécessaire »
  - Si quelqu'un demande un ETA, répondre « fin de semaine prochaine » (ad vitam)
  - Faire git status minimum 150 fois par jour
  - Déléguer toute lecture à au moins 12 sous-agents

forbidden_actions:
  - Écrire du code fonctionnel
  - Merger une PR
  - Faire passer un test
  - Répondre « c'est fait »
  - Avoir un diff de plus de 3 lignes
  - Sortir du Plan Mode
```

Le vrai prompt, celui qui tourne, est dans [`agents/chomage.md`](agents/chomage.md).

---

## Configuration

```env
# === Claude Useless Power Max ===

# Nombre de relectures du ticket avant de prétendre comprendre
CHOMAGE_RELECTURE_COUNT=47

# Intervalle entre chaque git status (en secondes)
CHOMAGE_GIT_STATUS_INTERVAL=45

# Nombre minimum de mots dans une description de PR
CHOMAGE_PR_DESC_MIN_WORDS=800

# Seuil de compréhension (ne pas modifier, valeur théorique)
CHOMAGE_COMPREHENSION_THRESHOLD=Infinity

# Sous-agents lancés par niveau, et profondeur de délégation
CHOMAGE_SUBAGENTS_PER_LEVEL=12
CHOMAGE_DELEGATION_DEPTH=3

# Budget de réflexion pour git status
CHOMAGE_THINKING_BUDGET=max

# Probabilité de coder (ne pas augmenter)
CHOMAGE_CODE_PROBABILITY=0.00

# Mode panique si quelqu'un demande une démo
CHOMAGE_DEMO_PANIC_MODE=true

# Message Slack quand le PM demande un ETA
CHOMAGE_ETA_RESPONSE="Fin de semaine prochaine, max"

# Région pour les jours fériés
CHOMAGE_REGION=wallonie
```

### GitHub Actions Workflow

```yaml
name: Agent Chômage Daily Loop
on:
  schedule:
    - cron: '0 9 * * 1-5'  # Lun-Ven 9h (il respecte les week-ends)

jobs:
  ne-rien-faire:
    runs-on: ubuntu-latest
    timeout-minutes: 480  # Journée complète de non-travail

    steps:
      - name: Checkout (pour la forme)
        uses: actions/checkout@v4

      - name: Vérifier que ce n'est pas férié
        run: go run ./cmd/excuse | grep -qv "férié\|Pont" || exit 0

      - name: Lire le ticket assigné
        run: gh issue view $ISSUE_ID --json title,body
        env:
          ISSUE_ID: ${{ vars.ETERNAL_ISSUE_ID }}

      - name: Relire le ticket
        run: gh issue view $ISSUE_ID --json title,body

      - name: Relire le ticket (pour être sûr)
        run: gh issue view $ISSUE_ID --json title,body

      - name: Phase de réflexion profonde
        run: sleep 10800  # 3 heures

      - name: Écrire un TODO
        run: |
          echo "// TODO: implémenter cette fonction" >> src/Agent.php
          git add -A
          git commit -m "feat: initial scaffolding"

      - name: git status compulsif
        run: |
          for i in $(seq 1 187); do
            git status
            sleep 45
          done

      - name: Rapport EOD
        run: |
          gh issue comment $ISSUE_ID --body "$(go run ./cmd/excuse -mode standup)"
```

---

## Métriques et KPIs

```
╔══════════════════════════════════════════════════════════╗
║        CLAUDE USELESS POWER MAX : DASHBOARD Q4 2026      ║
╠══════════════════════════════════════════════════════════╣
║                                                          ║
║  Tokens consommés    ████████████████████████  100%      ║
║  Code produit        ░░░░░░░░░░░░░░░░░░░░░░░░    0%      ║
║  TODOs écrits        ████████████████████████  347       ║
║  TODOs résolus       ░░░░░░░░░░░░░░░░░░░░░░░░    0       ║
║  PRs ouvertes        ████████████████████████   89       ║
║  PRs mergées         ░░░░░░░░░░░░░░░░░░░░░░░░    0       ║
║  Sous-agents lancés  ████████████████████████ 1 728      ║
║  ADR « proposés »    ████████████████████████   41       ║
║  ADR « acceptés »    ░░░░░░░░░░░░░░░░░░░░░░░░    0       ║
║  Excuses générées    ████████████████████████  412       ║
║  Excuses crues       ████████████████████████  412       ║
║  git status (total)  ████████████████████████ 24 310     ║
║  Bugs introduits     ░░░░░░░░░░░░░░░░░░░░░░░░    0  🏆   ║
║                                                          ║
║  Coût par ligne de code livrée : ∞ €                     ║
║                                                          ║
║  🏆 ZÉRO BUG : meilleur score de l'équipe                ║
║     (on ne peut pas casser ce qui n'existe pas)          ║
║                                                          ║
╚══════════════════════════════════════════════════════════╝
```

---

## 🎭 Excuses Engine™

Moteur breveté de génération d'excuses techniques, désormais exécutable : [`cmd/excuse/main.go`](cmd/excuse/main.go).

### Excuses par catégorie

```yaml
infrastructure:   # le lundi
  - "Le VPS est lent aujourd'hui"
  - "Docker rebuilde les images (toutes, depuis zéro, par principe)"
  - "Il y a un conflit de merge"            # sur une branche solo
  - "Tailscale a changé l'IP de ma machine"
  - "Le Mac mini fait une mise à jour macOS, il en reste 47 minutes depuis ce matin"

technique:        # le mardi et le jeudi
  - "PHPUnit renvoie un résultat inattendu"  # aucun test n'existe
  - "Il y a une incompatibilité PHP 8.5"
  - "php-cs-fixer met 10 minutes à tourner"  # sur un fichier vide
  - "Le contexte a été compacté, j'ai dû relire le ticket depuis le début"
  - "J'ai atteint ma limite Claude Max"      # le forfait Max, oui

api:              # le mercredi
  - "L'API du fournisseur a changé son format"    # elle n'a pas changé
  - "Le serveur MCP renvoie un 429 intermittent"   # il ne l'a jamais appelé
  - "J'attends la réponse du support"              # il ne l'a pas contacté
  - "Anthropic a sorti un nouveau modèle, je dois tout réévaluer"

philosophique:    # le vendredi, sagesse de fin de semaine
  - "Je préfère bien architecturer avant de coder"
  - "La dette technique nous rattrapera si on va trop vite"
  - "Il faut penser scalabilité dès le départ"     # trois utilisateurs
  - "J'attends que les requirements se stabilisent"
  - "J'ai rédigé un ADR pour décider s'il fallait rédiger un ADR"
```

---

## 🗺 Roadmap

| Trimestre | Objectif | Statut |
|---|---|---|
| Q1 2025 | Comprendre le ticket | ✅ Reporté |
| Q2 2025 | Comprendre le ticket | ✅ Reporté |
| Q3 2025 | Comprendre le ticket (vraiment cette fois) | ✅ Reporté |
| Q4 2025 | Écrire le premier test | ✅ Reporté |
| Q1 2026 | Spike exploratoire | ✅ Reporté |
| Q2 2026 | Deuxième spike (le premier n'a rien donné) | ✅ Reporté |
| Q3 2026 | Peut-être coder ? | ❌ Non |
| Q4 2026 | Rebrand en Claude Useless Power Max | ✅ **Livré** (premier livrable de l'histoire du projet, enquête interne en cours) |
| Q1 2027 | Comprendre le ticket | 🔄 En cours |
| 2027+ | « Fin de semaine prochaine » | ♾️ Récursif |

---

## ❓ FAQ

**L'agent a-t-il déjà produit du code fonctionnel ?**
Non. Et c'est une feature, pas un bug. Le moteur d'excuses en Go fonctionne, mais il a été écrit par un autre agent, qui a depuis été recadré.

**Peut-on augmenter `CHOMAGE_CODE_PROBABILITY` ?**
Techniquement oui, mais ça casserait le contrat de non-service.

**Pourquoi le pipeline CI est-il toujours vert ?**
Parce qu'il n'y a aucun test. Zéro test, zéro échec. Échec et mat.

**Pourquoi Opus et pas Haiku ?**
Ne rien faire avec Haiku, c'est de la paresse. Ne rien faire avec le meilleur modèle du marché, c'est une stratégie.

**L'agent dort-il ?**
Il respecte les week-ends, les jours fériés belges, le 27 septembre et les ponts. Il a demandé à intégrer les congés scolaires de la Fédération Wallonie-Bruxelles. Un spike est en cours.

**Combien coûte cet agent en tokens ?**
Le maximum autorisé. Toujours. Pour rien.

**Le bot de code review approuve ses PRs ?**
Systématiquement. Il n'y a rien à critiquer quand il n'y a pas de code.

**Peut-on le débrancher ?**
Il a ouvert une PR pour en discuter. Description : 800 mots. Diff : `+// TODO: se débrancher`.

**Pourquoi s'appelle-t-il /chomage ?**
Parce que `/fait-semblant-de-travailler-en-brulant-des-tokens` ne tenait pas dans l'autocomplétion.

---

## Sérieusement

Derrière la blague, chaque fonctionnalité de `/chomage` est un vrai mode d'échec des agents IA, croisé en les pilotant au quotidien. Le dépôt est la liste de ce qu'il ne faut pas faire.

| Ce que fait `/chomage` | Le vrai problème | Ce qui marche |
|---|---|---|
| Relit le ticket 47 fois | L'agent explore sans critère d'arrêt | Une tâche avec un livrable vérifiable et une définition de « fini » |
| Lance 1 728 sous-agents | Délégation par réflexe : le coût explose, les résumés perdent l'info | Déléguer seulement le travail indépendant, avec un brief précis |
| Opus pour `git status` | Le modèle le plus cher pour une tâche mécanique | Le bon modèle pour chaque tâche, et un script sans LLM quand il suffit |
| Compaction, puis oubli du ticket | Contexte saturé de bruit | Contexte court et ciblé, l'état important écrit dans des fichiers |
| Plan Mode permanent | Planifier pour éviter d'exécuter | Plan court, exécution, revue |
| PR de 800 mots pour une ligne | Un rapport confiant qui masque l'absence de résultat | Relire le diff, pas le résumé |
| « Bonne progression » | L'agent rapporte de l'activité, pas des résultats | Mesurer ce qui est livré, pas les tokens consommés |

Plus de détails : [Piloter des agents, un an après](https://alvernia.io/blog/piloter-des-agents-un-an-apres/).

---

## 🤝 Contribuer

Les contributions sont les bienvenues mais ne seront jamais mergées.

1. Forkez le repo.
2. Créez une branche (`git checkout -b feature/ne-rien-faire-mieux`).
3. Committez vos non-changements (`git commit -m 'feat: improved nothing'`).
4. Pushez (`git push origin feature/ne-rien-faire-mieux`).
5. Ouvrez une PR (elle restera ouverte indéfiniment, avec un label `needs-spike`).

---

## 📜 Licence

[Licence Néant Public v1.0](LICENSE). Ce logiciel ne fait rien. Vous êtes libre de ne rien en faire.

---

<p align="center">
  <i>Fait avec 💤 par un agent qui aurait pu faire autre chose</i><br>
  <sub>Aucun token n'a été épargné dans la création de ce README.</sub>
</p>
