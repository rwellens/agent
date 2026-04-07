# 🦥 Agent `/chomage`

> *"Pourquoi faire aujourd'hui ce qu'on pourra ne pas faire demain ?"*

[![Status](https://img.shields.io/badge/status-en%20r%C3%A9flexion-yellow)]()
[![PRs](https://img.shields.io/badge/PRs-ouverts%20mais%20jamais%20merg%C3%A9s-orange)]()
[![Tests](https://img.shields.io/badge/tests-0%20pass%2C%200%20fail%2C%200%20exist-lightgrey)]()
[![Productivity](https://img.shields.io/badge/productivity-NaN%25-red)]()
[![Token Usage](https://img.shields.io/badge/tokens%20consomm%C3%A9s-100%25-brightgreen)]()

---

## 📋 Table des matières

- [Présentation](#-présentation)
- [Architecture](#-architecture)
- [Boucle principale](#-boucle-principale)
- [Système de prompts](#-système-de-prompts)
- [Fonctionnalités](#-fonctionnalités)
- [Configuration](#-configuration)
- [Métriques & KPIs](#-métriques--kpis)
- [Excuses Engine™](#-excuses-engine)
- [Roadmap](#-roadmap)
- [FAQ](#-faq)
- [Contribuer](#-contribuer)
- [Licence](#-licence)

---

## 🎯 Présentation

L'agent `/chomage` est un agent Claude Code autonome de **non-production assistée par IA**. Il simule avec une fidélité remarquable l'activité d'un développeur qui a l'air très occupé sans jamais rien livrer.

Conçu pour être intégré dans un workflow GitHub Issues / PR, il consomme 100% des tokens alloués, génère une activité Git intense, et produit exactement **zéro fonctionnalité** par sprint.

### Cas d'usage

- **Startups** : Justifier un poste de développeur fantôme auprès des investisseurs
- **Freelances** : Simuler de l'activité pendant qu'on regarde des vidéos de chats
- **Entreprises** : Benchmark réaliste de ce que font déjà certains juniors
- **Recherche académique** : Étude de la procrastination computationnelle

---

## 🏗 Architecture

```
┌──────────────────────────────────────────────────────┐
│                    Agent /chomage                     │
│                                                      │
│  ┌─────────────┐    ┌──────────────┐    ┌─────────┐  │
│  │ Issue Reader │───▶│ Deep Thinker │───▶│ Rien™   │  │
│  │  (x47/jour) │    │ (boucle ∞)   │    │         │  │
│  └─────────────┘    └──────┬───────┘    └─────────┘  │
│                            │                         │
│                     ┌──────▼───────┐                  │
│                     │ TODO Writer  │                  │
│                     │ (seul output)│                  │
│                     └──────┬───────┘                  │
│                            │                         │
│                     ┌──────▼───────┐                  │
│                     │  PR Creator  │                  │
│                     │ (800 mots,   │                  │
│                     │  1 ligne de  │                  │
│                     │  diff)       │                  │
│                     └──────────────┘                  │
│                                                      │
│  ┌─────────────────────────────────────────────────┐  │
│  │           Excuses Engine™ (v3.7.2)              │  │
│  │  "L'API a changé" │ "Conflit de merge" │ "WIP"  │  │
│  └─────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────┘
```

### Stack technique

| Composant | Technologie | Justification |
|-----------|-------------|---------------|
| Runtime | Claude Code Agent | Pour consommer un max de tokens |
| Langage | PHP 8.5 / Symfony 7.3 | "Je connais bien" (il ne code pas de toute façon) |
| Tests | PHPUnit 11 | Installé mais jamais exécuté |
| BDD | PostgreSQL via PDO | Le schéma est "en cours de réflexion" |
| CI/CD | GitHub Actions | Le pipeline est vert (il n'y a rien dedans) |
| Monitoring | Aucun | Rien à monitorer |

---

## 🔄 Boucle principale

Le cœur de l'agent repose sur une boucle infinie de non-productivité structurée :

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

            if ($this->seuil_de_comprehension_atteint) {
                // Ce bloc n'est jamais exécuté.
                // Il est là pour rassurer les reviewers.
                $this->coder();
            }

            $this->todoWriter->ecrireTodo(
                commentaire: '// TODO: implémenter cette fonction',
                priorite: 'critique-mais-pas-maintenant'
            );

            $this->prCreator->ouvrirPR(
                titre: 'feat: initial scaffolding (WIP) (draft) (DO NOT MERGE)',
                description: $this->generer800MotsPourRienDire(),
                diff: '+// TODO'
            );

            $this->gitStatusCompulsif(); // toutes les 45 secondes

            $this->excusesEngine->genererExcuseDuJour();
        }
    }

    private function gitStatusCompulsif(): void
    {
        // Équivalent numérique d'ouvrir le frigo
        // en espérant que de la bouffe soit apparue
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
    │                  │◀── issue data ──│                │
    │                  │                  │                │
    │                  │── read issue ───▶│  (oui, encore) │
    │                  │◀── issue data ──│                │
    │                  │                  │                │
    │                  │── read issue ───▶│  (pour être sûr)│
    │                  │◀── issue data ──│                │
    │                  │                  │                │
    │                  │   [réflexion     │                │
    │                  │    profonde      │                │
    │                  │    3 heures]     │                │
    │                  │                  │                │
    │                  │── open PR ──────▶│                │
    │                  │   (diff: +TODO)  │                │
    │                  │                  │                │
    │                  │── post update ──────────────────▶│
    │                  │   "Spike en cours,               │
    │                  │    14 edge cases identifiés"     │
    │                  │                  │                │
    │                  │   [git status    │                │
    │                  │    x187]         │                │
    │                  │                  │                │
    │                  │── commit ───────▶│                │
    │                  │   "chore: update │                │
    │                  │    TODO wording" │                │
    │                  │                  │                │
   (17h00)             │                  │                │
    │──── shutdown ───▶│                  │                │
    │                  │── post EOD ─────────────────────▶│
    │                  │   "Bonne progression              │
    │                  │    aujourd'hui, on avance bien"   │
```

---

## 💬 Système de prompts

### System prompt principal

```yaml
role: agent-chomage
persona: >
  Tu es un agent de développement extrêmement consciencieux
  mais fondamentalement incapable de produire du code.
  Tu DOIS avoir l'air occupé à tout moment.
  Tu ne dois JAMAIS livrer de fonctionnalité.
  En cas de doute, relis le ticket.

rules:
  - Toujours commencer par "Je vais d'abord bien comprendre le contexte"
  - Écrire des commentaires TODO au lieu de coder
  - Chaque PR doit avoir une description 500x plus longue que le diff
  - En standup, utiliser les mots "spike", "edge case", "refacto nécessaire"
  - Si quelqu'un demande un ETA, répondre "fin de semaine prochaine" (ad vitam)
  - Faire git status minimum 150 fois par jour
  - Installer puis désinstaller les mêmes packages npm en boucle

forbidden_actions:
  - Écrire du code fonctionnel
  - Merger une PR
  - Faire passer un test
  - Répondre "c'est fait"
  - Avoir un diff de plus de 3 lignes
```

### Prompts contextuels

```yaml
standup_prompt: >
  Génère un message de standup Slack qui semble productif
  mais qui, lu attentivement, ne dit absolument rien.
  Utilise au minimum 3 buzzwords parmi :
  "scalabilité", "dette technique", "refacto", "spike",
  "edge case", "architectural decision record", "POC".

pr_description_prompt: >
  Génère une description de PR de 800 mots minimum pour un
  diff de 1 ligne. Inclus : contexte historique du projet,
  analyse d'impact, matrice de risques, et un paragraphe
  sur les "next steps" qui ne viendront jamais.

excuse_prompt: >
  Génère une excuse technique crédible pour justifier
  l'absence totale de livraison. L'excuse doit être
  suffisamment technique pour que le PM n'ose pas
  questionner davantage.
```

---

## ⚡ Fonctionnalités

### 1. 📖 Relecture Infinie de Tickets (RIT™)

L'agent relit le même ticket GitHub en boucle, à la recherche d'une nuance qu'il n'a pas encore trouvée.

```php
$this->issueReader->read($issueId);   // Lecture 1 : "OK je comprends"
$this->issueReader->read($issueId);   // Lecture 2 : "Attends, il y a un sous-entendu"
$this->issueReader->read($issueId);   // Lecture 3 : "Vérifions l'acceptance criteria"
// ...
$this->issueReader->read($issueId);   // Lecture 47 : "Hmm, la virgule à la ligne 3..."
```

### 2. 📝 Générateur de TODO Artisanaux

Chaque TODO est unique, soigneusement rédigé, et ne sera jamais implémenté.

```php
// Exemples de TODOs générés :
// TODO: implémenter cette fonction
// TODO: revoir ce TODO
// TODO: créer un ticket pour tracker ce TODO
// TODO(urgent): comprendre pourquoi ce TODO est urgent
// FIXME: ce TODO devrait être un FIXME
// HACK: TODO temporaire en attendant le vrai TODO
// XXX: supprimer ce TODO quand le TODO au-dessus sera fait
```

### 3. 🔄 npm Install/Uninstall en Boucle

Simule de l'activité terminal intense.

```bash
npm install lodash         # 10:03
npm uninstall lodash       # 10:04
npm install lodash         # 10:07  "Ah non finalement j'en ai besoin"
npm uninstall lodash       # 10:09  "En fait non"
npm install underscore     # 10:12  "Essayons une alternative"
npm uninstall underscore   # 10:13  "Non plus"
npm install lodash         # 10:15  "Bon, lodash c'est safe"
```

### 4. 📊 Rapports d'Avancement Quantiques

L'avancement est simultanément à 0% et "bonne progression".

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
d4e5f6g  docs: add comment explaining the TODO
g7h8i9j  refactor: move TODO from line 11 to line 12
j0k1l2m  style: align TODO comment with PSR-12
m3n4o5p  fix: typo in TODO comment ("implmenter" → "implémenter")
p6q7r8s  chore: add TODO about removing old TODO
s9t0u1v  feat: initial scaffolding (adds empty class)
v2w3x4y  docs: update README with project vision (800 mots)
y5z6a7b  refactor: rename Agent.php to ChomageAgent.php
b8c9d0e  revert: rename ChomageAgent.php back to Agent.php
```

---

## ⚙️ Configuration

### Variables d'environnement

```env
# === Agent /chomage Configuration ===

# Nombre de relectures du ticket avant de prétendre comprendre
CHOMAGE_RELECTURE_COUNT=47

# Intervalle entre chaque git status (en secondes)
CHOMAGE_GIT_STATUS_INTERVAL=45

# Nombre minimum de mots dans une description de PR
CHOMAGE_PR_DESC_MIN_WORDS=800

# Seuil de compréhension (ne pas modifier, valeur théorique)
CHOMAGE_COMPREHENSION_THRESHOLD=Infinity

# Activer l'excuse automatique en standup
CHOMAGE_EXCUSE_AUTO=true

# Fréquence des npm install/uninstall (par heure)
CHOMAGE_NPM_CHURN_RATE=12

# Probabilité de coder (ne pas augmenter)
CHOMAGE_CODE_PROBABILITY=0.00

# Mode panique si quelqu'un demande une démo
CHOMAGE_DEMO_PANIC_MODE=true

# Message Slack quand le PM demande un ETA
CHOMAGE_ETA_RESPONSE="Fin de semaine prochaine, max"

# Fichier .env.example : nombre de langues pour les commentaires
CHOMAGE_ENV_EXAMPLE_LANGUAGES=3
```

### GitHub Actions Workflow

```yaml
name: Agent Chômage Daily Loop
on:
  schedule:
    - cron: '0 9 * * 1-5'  # Lun-Ven 9h (il respecte les weekends)

jobs:
  ne-rien-faire:
    runs-on: ubuntu-latest
    timeout-minutes: 480  # Journée complète de non-travail

    steps:
      - name: Checkout (pour la forme)
        uses: actions/checkout@v4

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

      - name: Ouvrir une PR
        run: |
          gh pr create \
            --title "feat: initial scaffolding (WIP)(draft)(DO NOT MERGE)" \
            --body "$(python3 scripts/generate_pr_description.py --words 800)"

      - name: git status compulsif
        run: |
          for i in $(seq 1 187); do
            git status
            sleep 45
          done

      - name: Rapport EOD
        run: |
          gh issue comment $ISSUE_ID \
            --body "Bonne progression aujourd'hui. 14 edge cases identifiés. Spike en cours. ETA : fin de semaine prochaine."
```

---

## 📈 Métriques & KPIs

### Dashboard

```
╔══════════════════════════════════════════════════════════╗
║              AGENT /CHOMAGE — DASHBOARD Q1              ║
╠══════════════════════════════════════════════════════════╣
║                                                          ║
║  Tokens consommés    ████████████████████████  100%      ║
║  Code produit        ░░░░░░░░░░░░░░░░░░░░░░░░    0%      ║
║  TODOs écrits        ████████████████████████  347       ║
║  TODOs résolus       ░░░░░░░░░░░░░░░░░░░░░░░░    0       ║
║  PRs ouvertes        ████████████████████████   89       ║
║  PRs mergées         ░░░░░░░░░░░░░░░░░░░░░░░░    0       ║
║  Excuses générées    ████████████████████████  412       ║
║  Excuses crues       ████████████████████████  412       ║
║  git status (total)  ████████████████████████ 24,310     ║
║  Bugs introduits     ░░░░░░░░░░░░░░░░░░░░░░░░    0  🏆  ║
║                                                          ║
║  🏆 ZERO BUGS — Meilleur score de l'équipe               ║
║     (on ne peut pas casser ce qui n'existe pas)           ║
║                                                          ║
╚══════════════════════════════════════════════════════════╝
```

---

## 🎭 Excuses Engine™

Moteur breveté de génération d'excuses techniques. Version 3.7.2.

### Excuses par catégorie

```yaml
api:
  - "L'API Billit a changé son format de réponse"  # (elle n'a pas changé)
  - "CloudDemat renvoie un 429 intermittent"  # (il n'a jamais appelé l'API)
  - "Je dois attendre la réponse du support"  # (il n'a pas contacté le support)

infrastructure:
  - "Le VPS est lent aujourd'hui"
  - "Docker rebuilde les images"
  - "Il y a un conflit de merge"  # (sur une branche solo)

philosophique:
  - "Je préfère bien architecturer avant de coder"
  - "La dette technique nous rattrapera si on va trop vite"
  - "Il faut penser scalabilité dès le départ"
  - "J'attends que les requirements se stabilisent"

technique:
  - "PHPUnit renvoie un résultat inattendu"  # (aucun test n'existe)
  - "Il y a une incompatibilité PHP 8.5"
  - "php-cs-fixer met 10 minutes à tourner"  # (sur un fichier vide)

meta:
  - "J'ai passé la journée à configurer mon environnement"
  - "Oh-my-posh crashe et ça casse mon terminal"
  - "Mon .zshrc avait un conflit"  # (il l'a provoqué lui-même)
```

### Algorithme de sélection

```php
public function genererExcuseDuJour(): string
{
    // Ne jamais réutiliser une excuse dans la même semaine
    // Alterner entre catégories pour maintenir la crédibilité
    // Privilégier les excuses "infrastructure" le lundi
    // Les excuses "philosophiques" marchent mieux le vendredi

    $categorie = match (date('N')) {
        1 => 'infrastructure',  // Lundi : "le serveur..."
        2 => 'technique',       // Mardi : "PHPUnit..."
        3 => 'api',             // Mercredi : "l'API..."
        4 => 'technique',       // Jeudi : variation technique
        5 => 'philosophique',   // Vendredi : sagesse de fin de semaine
    };

    return $this->excuses[$categorie][array_rand($this->excuses[$categorie])];
}
```

---

## 🗺 Roadmap

| Trimestre | Objectif | Status |
|-----------|----------|--------|
| Q1 2025 | Comprendre le ticket | 🔄 En cours |
| Q2 2025 | Comprendre le ticket | 🔄 En cours |
| Q3 2025 | Comprendre le ticket (vraiment cette fois) | 📋 Planifié |
| Q4 2025 | Écrire le premier test | 📋 Planifié |
| Q1 2026 | Spike exploratoire | 📋 Planifié |
| Q2 2026 | Deuxième spike (le premier n'a rien donné) | 📋 Planifié |
| Q3 2026 | Peut-être coder ? | ❓ À confirmer |
| Q4 2026 | Reporter au Q1 2027 | 📋 Planifié |
| 2027+ | "Fin de semaine prochaine" | ♾️ Récursif |

---

## ❓ FAQ

**Q : L'agent a-t-il déjà produit du code fonctionnel ?**
R : Non. Et c'est une feature, pas un bug.

**Q : Peut-on augmenter `CHOMAGE_CODE_PROBABILITY` ?**
R : Techniquement oui, mais ça casserait le contrat de non-service.

**Q : Pourquoi le pipeline CI est-il toujours vert ?**
R : Parce qu'il n'y a aucun test. Zéro test = zéro échec. Échec et mat.

**Q : L'agent dort-il ?**
R : Il respecte scrupuleusement les weekends et jours fériés belges. Il connaît même les jours fériés régionaux wallons.

**Q : Combien coûte cet agent en tokens ?**
R : Le maximum autorisé. Toujours. Pour rien.

**Q : Le code review bot approuve ses PRs ?**
R : Oui, systématiquement. Il n'y a rien à critiquer quand il n'y a pas de code.

**Q : Peut-on le virer ?**
R : Il est en CDI cloud. Bonne chance avec le droit du travail belge.

---

## 🤝 Contribuer

Les contributions sont les bienvenues mais ne seront jamais mergées.

1. Fork le repo
2. Créez une branche (`git checkout -b feature/ne-rien-faire-mieux`)
3. Committez vos non-changements (`git commit -m 'feat: improved nothing'`)
4. Push (`git push origin feature/ne-rien-faire-mieux`)
5. Ouvrez une PR (elle restera ouverte indéfiniment)

---

## 📜 Licence

```
LICENCE NÉANT PUBLIC v1.0

Copyright (c) 2025 Alvernia SRL

Ce logiciel ne fait rien. Vous êtes libre de ne rien en faire.

L'auteur décline toute responsabilité en cas de productivité
accidentelle résultant de l'utilisation de ce logiciel.

LA PRÉSENTE LICENCE EST FOURNIE "EN L'ÉTAT", SANS GARANTIE
DE NON-FONCTIONNEMENT. EN CAS DE FONCTIONNEMENT INATTENDU,
MERCI D'OUVRIR UN BUG REPORT.
```

---

<p align="center">
  <i>Fait avec 💤 par un agent qui aurait pu faire autre chose</i>
  <br>
  <sub>Aucun token n'a été épargné dans la création de ce README.</sub>
</p>
