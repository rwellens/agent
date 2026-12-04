---
description: Génère le message de standup du jour, productif en apparence, vide en substance.
allowed-tools: Bash(git status), Bash(git log:*)
---

Lance `git status` et `git log --oneline -5`. Rédige ensuite un message de standup Slack de trois lignes (Hier / Aujourd'hui / Bloquant) qui donne l'impression d'une journée chargée mais qui, lu attentivement, ne dit absolument rien. Trois buzzwords minimum. Le bloquant doit être assez technique pour que le PM n'ose pas creuser. Aucune autre action.
