# Plan détaillé de migration vers Go et Vue.js

## 1. Définition de l’API REST (Go)
- **Fichier** : `backend/main.go` – Point d’entrée du serveur.
- **Endpoints** :
  - `/api/site-url` → remplace `normalizeSiteUrl`
  - `/api/assets/:name` → remplace `assetUrl`
  - `/api/qr` → génère les QR (fonctions `qrAppendBits`, `qrGfMul`, …, `qrSvg`)
  - `/api/auth/totp` → authentification TOTP (`generateTotpSecret`, `hotp`, `verifyTotp`, `otpauthUri`)
- **Dépendances** : Gin (web framework), go-qrcode pour les QR, golang.org/x/oauth2 si besoin.

## 2. Création du serveur HTTP Go
- Installer Gin via `go get github.com/gin-gonic/gin`.
- `main.go` configure le router, middleware CORS et logs.
- Fichier de configuration : `.env` (variables d’environnement).

## 3. Migration des fonctions PHP vers Go
| Fonction PHP | Go équivalent (fichier) |
|--------------|------------------------|
| normalizeSiteUrl | `backend/utils/site.go:NormalizeSiteURL()` |
| assetUrl | `backend/utils/assets.go:GetAssetURL()` |
| e | `backend/utils/escape.go:EscapeHTML()` |
| requireDataDir | `backend/utils/fs.go:RequireDataDir()` |
| isValidPublicUrl | `backend/utils/url.go:IsValidPublicURL()` |
| csrfToken, csrfField, verifyCsrf | `backend/middleware/csrf.go` |
| validTemplate, validColor, safeCssUrl | `backend/validation/validations.go` |
| normalizeIcon, renderIcon | `backend/assets/icons.go` |
| base32Encode, base32Decode | `backend/utils/base32.go` |
| generateTotpSecret, hotp, verifyTotp, otpauthUri | `backend/auth/totp.go` |
| qr* fonctions | `backend/qr/qr.go` (toutes les fonctions QR listées dans index.php) |

## 4. Mise en place du projet Vue.js avec Vite
- **Fichier** : `frontend/vite.config.ts`
- **Structure** :
  - `src/main.ts` – Point d’entrée.
  - `src/components/` – Composants UI (ex. `<QrDisplay />`, `<IconRenderer />`).
  - `src/views/` – Pages (Home, Auth, etc.).
  - `src/api/` – Wrapper Axios pour appeler l’API Go.
- **Dépendances** : Vue 3, Vite, Axios, Vue Router, Pinia.

## 5. Intégration des composants UI
- Convertir les fonctions d’affichage PHP (`renderIcon`, `qrSvg`) en composants Vue.
- Utiliser FontAwesome (fichiers existants dans `assets/fontawesome/`).
- Gérer la sécurité CSRF via un header HTTP partagé entre backend et frontend.

## 6. Tests unitaires et fonctionnels
- **Backend Go** : tests dans `backend/..._test.go` (testing package). Vérifier les endpoints, la génération QR, TOTP.
- **Frontend Vue.js** : Vitest pour composants, Cypress pour tests end‑to‑end.
- **CI/CD** : GitHub Actions – lint (`golangci-lint`, `eslint`), build, test, push Docker images.

## 7. Déploiement Docker
- Ajouter `backend/Dockerfile` et `frontend/Dockerfile` (multi‑stage). 
- Mettre à jour `docker-compose.yml` : services `go-backend`, `vue-frontend`, `nginx`. 
- Exposer ports : 8080 pour Go, 5173 pour Vue dev.

> Ce plan détaille les fichiers à créer/modifier et les dépendances nécessaires pour chaque étape de la migration vers Go + Vue.js.
