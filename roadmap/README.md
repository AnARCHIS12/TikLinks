# Feuille de route vers Go et Vue.js

## Présentation du projet actuel
Le site est actuellement une application PHP monolithique (≈2050 lignes dans `index.php`). Il gère à la fois le backend (logique métier, génération d’images QR, authentification, etc.) et le frontend (templates HTML). Le code contient des fonctions utilitaires pour la sécurité, la gestion des ressources statiques, l’affichage d’icônes, etc.

## Objectifs de migration
1. **Backend Go** – Remplacer PHP par un service Go léger et performant, exposant une API REST/JSON. 
2. **Frontend Vue.js** – Construire une SPA avec Vue 3 pour consommer l’API backend. 
3. **Tests & CI/CD** – Garantir la qualité du code grâce à des tests unitaires, d’intégration et un pipeline automatisé.
4. **Déploiement Dockerisé** – Continuer d’utiliser Docker (via `docker-compose.yml`) pour une production stable.

## Grandes étapes
1. **Analyse & découpage** – Identifier les modules PHP existants et définir l’API Go correspondante.
2. **Architecture backend** – Choisir un framework Go (Gin, Echo…) et établir la structure du projet (handlers, services, models).
3. **Implémentation API** – Reproduire la logique métier : génération QR, authentification, etc., en Go.
4. **Frontend Vue.js** – Créer les composants, router, store, puis consommer l’API backend.
5. **Tests** – Unitaires (Go testing, Vitest pour Vue), tests d’intégration et de bout‑en‑bout (Cypress ou Playwright).
6. **CI/CD** – GitHub Actions/GitLab CI : lint, build, test, push Docker images.
7. **Déploiement** – Mise à jour du `docker-compose.yml` pour inclure les services Go/Vue et configuration Nginx.

## Calendrier estimatif (6‑8 semaines)
| Phase | Durée | Date de début | Date d’échéance |
|-------|-------|---------------|-----------------|
| Analyse & découpage | 1 semaine | 01/12/2026 | 07/12/2026 |
| Architecture backend | 1 semaine | 08/12/2026 | 14/12/2026 |
| Implémentation API | 2 semaines | 15/12/2026 | 28/12/2026 |
| Frontend Vue.js | 1 semaine | 29/12/2026 | 04/01/2027 |
| Tests & CI/CD | 1 semaine | 05/01/2027 | 11/01/2027 |
| Déploiement | 1 semaine | 12/01/2027 | 18/01/2027 |

*Cette feuille de route est indicative et pourra être ajustée en fonction des contraintes techniques rencontrées.*
