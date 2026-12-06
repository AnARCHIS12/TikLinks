# TikLinks

<p align="center">
  <img src="../../docs/assets/logo.png" alt="TikLinks" width="320">
</p>

> Page de liens auto-hébergée, orientée réseaux libres : serveur Go, interface Vue 3, base SQLite.<br>
> L'interface elle-même n'existe pour l'instant qu'en français.

![statut](../../docs/assets/badges/statut.svg) ![pile](../../docs/assets/badges/pile.svg) ![docker](../../docs/assets/badges/docker.svg) ![licence](../../docs/assets/badges/licence.svg)

[Esperanto](../../README.md) • **Français** • [English](README.en.md) • [Español](README.es.md)

## Démarrage rapide

```bash
docker compose up -d
```

Puis ouvrir `http://localhost:4242`. Les données sont dans le volume Docker `tiklinks-data`.

Ou avec l'image publique :

```bash
docker run -d --name tiklinks -p 4242:4242 -v tiklinks-data:/data liberchat/tiklinks:latest
```

## Passage depuis la version PHP

Une installation Docker Compose existante migre seule, sur le même volume :

```bash
git pull
```

```bash
docker compose up -d
```

- Avant la première reprise, la base est copiée sous le nom `linkdata.sqlite.avant-go-<date>`. Si la copie échoue, le service ne démarre pas.
- Comptes, mots de passe, secrets 2FA, profils, liens et anciennes adresses `index.php?u=pseudo` sont conservés. Les sessions ouvertes sont à rouvrir.
- La copie contient les empreintes des mots de passe et les secrets 2FA : supprime-la une fois la bascule validée. Elle ne remplace pas une sauvegarde externe.
- L'image publique `liberchat/tiklinks:latest` contient la version Go (`amd64` et `arm64`). Une installation créée avec `docker run` migre avec `docker pull liberchat/tiklinks:latest`, puis en relançant le conteneur avec le même volume. La dernière image PHP reste disponible sous `liberchat/tiklinks:php-8.3.36`.

Ne jamais utiliser `docker compose down -v` : cela supprime les données.
Retour à PHP et détails : [documentation du serveur Go](../../docs/server.md).

## Fonctionnalités

| Domaine | Contenu |
|---|---|
| Comptes | Inscription, connexion, changement de mot de passe, double authentification TOTP avec QR code généré localement |
| Profil | Nom affiché, bio, avatar, lien de profil, photo d'administration séparée |
| Liens | 200 par compte, ordre, activation et désactivation, choix de l'icône |
| Icônes | Logos du Fediverse et de Bluesky (AT Protocol) mis en avant, Font Awesome local, image distante |
| Vidéos | 100 par compte ; les réseaux propriétaires sont refusés pour les nouveaux ajouts |
| Thèmes | CyberPunk, Punk, Artiste, Vaporwave, Minimaliste, Perso (couleurs et image de fond) |
| Interface | En français, adaptée au mobile |

## Aperçu

### Page d'accueil

![Page d'accueil](../../docs/assets/screenshots/home.png)

### Page publique

![Page publique](../../docs/assets/screenshots/public.png)

### Gestion des liens

![Gestion des liens](../../docs/assets/screenshots/admin.png)

### Sur mobile

![Sur mobile](../../docs/assets/screenshots/mobile.png)

## Configuration

| Variable | Rôle |
|---|---|
| `TIKLINKS_PORT` | Port publié par Docker Compose (4242) |
| `TIKLINKS_SITE_URL` | Adresse publique. En `https://`, les cookies exigent HTTPS ; laisser vide pour un accès local en HTTP |
| `TIKLINKS_TRUSTED_PROXIES` | Adresse du relais placé devant TikLinks. À définir derrière un relais, sinon tout le monde partage les mêmes limites de tentatives |
| `TIKLINKS_DATA_DIR` | Dossier des données (`/data`, sinon `tiklinks-data/`) |
| `TIKLINKS_DB_PATH` | Chemin complet de la base SQLite |
| `PORT`, `TIKLINKS_BIND` | Port et adresse d'écoute, hors Docker Compose |

```bash
TIKLINKS_SITE_URL=https://liens.example.org docker compose up -d
```

## Sans Docker

Prérequis : Go 1.26 ou plus récent, un compilateur C, Node.js et npm.

```bash
(cd frontend && npm ci && npm run build)
```

```bash
(cd backend && go build -o tiklinks ./cmd/tiklinks && ./tiklinks)
```

## Adresses

| Adresse | Page |
|---|---|
| `/` | Accueil |
| `/register` | Inscription |
| `/login` | Connexion |
| `/admin` | Administration (connexion requise) |
| `/u/{pseudo}` | Page publique |

Les anciennes adresses `?u=` et `?action=` redirigent vers ces pages.

## Sécurité

- Mots de passe hachés avec bcrypt, compatibles avec les comptes de la version PHP
- Requêtes SQL préparées
- Contrôle de l'origine et d'un en-tête dédié contre les requêtes intersites
- Cookies de session `HttpOnly`, politique de sécurité du contenu
- Limitation des tentatives
- Aucun CDN : icônes et interface servies localement

## Compatibilité

| Cible | État |
|---|---|
| Docker Compose | Migration depuis PHP essayée sur un volume de test |
| Sans Docker, Linux | Prise en charge |
| Image publique `liberchat/tiklinks:latest` | Publiée, `amd64` et `arm64` |

## Structure

```
backend/        Serveur Go (API et service de l'interface)
frontend/       Interface Vue 3
assets/         Icônes et logos de l'application
docker/         Dockerfile et services Compose
docs/           Documentation, traductions et captures
legacy/php/     Ancienne version PHP et ses tests
compose.yaml    Point d'entrée de Docker Compose
```

## Ancienne version PHP

Elle reste dans le dépôt pour le retour arrière. Arrêter d'abord le service Go :

```bash
docker compose stop tiklinks
```

```bash
docker compose --profile php up -d --build tiklinks-php
```

Mise à jour de sécurité du 21 octobre 2026 : les vulnérabilités critiques CVE-2026-109618 et CVE-2026-109619 concernent le moteur PHP. `legacy/php/Dockerfile` utilise `php:8.3.36-cli-alpine`, version corrigée. Hors Docker, il faut PHP 8.2.35, 8.3.36, 8.4.27, 8.5.12 ou plus récent. [Avis officiel](https://www.php.net/index.php#2026-10-21-5).

Avec `php -S`, mets à jour `legacy/php/index.php` : les versions précédentes laissaient télécharger le journal de la base (`.sqlite-wal`) lorsqu'elle était dans le dossier du site.

## Contribuer

Avant de proposer un changement :

```bash
(cd frontend && npm test)
```

```bash
(cd backend && go test ./...)
```

Le test Go exige un compilateur C. Pour la version PHP :

```bash
TIKLINKS_DB_PATH=/tmp/tiklinks-test.sqlite php legacy/php/tests/security_test.php
```

## Licence

MIT, voir [LICENSE](../../LICENSE). Les logos de `assets/icons/net/` ont leur propre [attribution](../../assets/icons/net/LICENSE.md).

> Astuce : mets l'adresse `/u/tonpseudo` dans la bio de tes réseaux.

## Feuille de route de la migration

La migration vers Go et Vue.js est décrite dans le répertoire **docs/roadmap**, rédigé avant la réécriture :

- [`docs/roadmap/README.md`](../../docs/roadmap/README.md) : introduction à la feuille de route
- [`docs/roadmap/plan.md`](../../docs/roadmap/plan.md) : tâches, fichiers à créer ou modifier, dépendances

Étapes prévues :

1. Analyse et découpage du code PHP existant.
2. Architecture du serveur Go (Gin, handlers, services).
3. Réalisation de l'API REST et migration des fonctions PHP (`normalizeSiteUrl`, `assetUrl`, `qrSvg`, etc.).
4. Mise en place du projet Vue.js avec Vite et intégration des composants d'interface.
5. Tests unitaires et fonctionnels (Go testing, Vitest, Cypress).
6. CI/CD et déploiement Docker.
