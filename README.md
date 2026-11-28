# (existing content from line1 to 288)

## Migration roadmap

La migration vers Go et Vue.js est détaillée dans le répertoire **roadmap**.
- **`roadmap/README.md`** : introduction à la feuille de route.
- **`roadmap/plan.md`** : tâches spécifiques, fichiers à créer/modifier, dépendances.
- **`roadmap/diagramme.png`** : diagramme d’architecture illustrant le backend Go, le frontend Vue.js et les services auxiliaires (Docker, CI/CD).

Les étapes clés sont :
1. Analyse & découpage du code PHP existant.
2. Architecture backend Go (Gin, handlers, services).
3. Implémentation API REST et migration des fonctions PHP (`normalizeSiteUrl`, `assetUrl`, `qrSvg`, etc.).
4. Mise en place du projet Vue.js avec Vite et intégration des composants UI.
5. Tests unitaires & fonctionnels (Go testing, Vitest, Cypress).
6. CI/CD et déploiement Docker.

Ces documents guident la transition technique et le planning estimatif.
