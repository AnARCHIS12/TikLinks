# TikLinks Backend (Go)

Backend Go pour l'application TikLinks - page de liens orientée réseaux sociaux libres.

## Fonctionnalités

- Inscription et connexion (bcrypt, compatible avec les comptes de la version PHP)
- Double authentification TOTP avec QR code généré localement
- Profil, liens, vidéos de réseaux sociaux libres, 6 thèmes dont un personnalisé
- Limitation des tentatives, protection contre les requêtes intersites
- Application Vue embarquée dans le binaire

## Compilation (depuis la racine du dépôt)

```bash
(cd frontend && npm ci && npm run build)
```

```bash
(cd backend && go build -o tiklinks ./cmd/tiklinks && ./tiklinks)
```

La compilation du frontend est obligatoire avant celle du binaire.

## Configuration

| Variable | Rôle |
|---|---|
| `TIKLINKS_DATA_DIR` | Dossier des données (`/data`, sinon `./tiklinks-data`) |
| `TIKLINKS_DB_PATH` | Chemin de la base SQLite |
| `PORT`, `TIKLINKS_BIND` | Port (4242) et adresse d'écoute (toutes) |
| `TIKLINKS_SITE_URL` | Adresse publique ; en `https://`, les cookies exigent HTTPS |
| `TIKLINKS_CAPTCHA` | `off` désactive la preuve anti-robot à l'inscription (active seulement en HTTPS) |
| `TIKLINKS_TRUSTED_PROXIES` | Relais autorisés à transmettre l'adresse cliente. Obligatoire derrière un relais, sinon tout le monde partage les mêmes limites |

## Docker

Depuis la racine du dépôt (les services sont décrits dans `docker/compose.yml`) :

```bash
docker compose up -d
```

Image publiée (`amd64`, `arm64`) :

```bash
docker run -d --name tiklinks -p 4242:4242 -v tiklinks-data:/data liberchat/tiklinks:latest
```

La dernière image PHP reste disponible sous `liberchat/tiklinks:php-8.3.36`.

## Passage automatique depuis la version PHP

Avec une installation Docker Compose, récupère le dépôt puis relance :

```bash
git pull
```

```bash
docker compose up -d
```

L'image est reconstruite et reprend le même volume `tiklinks-data`. Au premier
démarrage sur une base PHP, une copie `linkdata.sqlite.avant-go-<date>` est écrite à
côté de la base ; si elle échoue, le service refuse de démarrer et la base reste
intacte. Ensuite seules des colonnes et des tables sont ajoutées. Les comptes, mots
de passe, secrets 2FA et anciennes adresses `index.php?u=pseudo` restent valables.
Les sessions ouvertes sont à rouvrir.

Sans Docker, les données `tiklinks-data/` à la racine du dépôt sont retrouvées
automatiquement ; sinon, indique-les avec `TIKLINKS_DATA_DIR`.

Derrière un relais, définis `TIKLINKS_TRUSTED_PROXIES`.

### Revenir à PHP

Depuis la racine du dépôt, sur le même volume :

```bash
docker compose stop tiklinks
```

```bash
docker compose --profile php up -d --build tiklinks-php
```

Sans Docker, avec le serveur intégré de PHP :

```bash
(cd legacy/php && php -S 127.0.0.1:4242 index.php)
```

Les données restées dans `tiklinks-data/` à la racine du dépôt sont retrouvées. Une
installation Apache qui servait la racine doit désormais pointer vers
`/legacy/php/index.php` (liens symboliques autorisés) et définir `TIKLINKS_SITE_URL` en
conséquence. Le `.htaccess` racine continue de refuser les bases et leurs copies.

PHP affiche une icône de lien générique à la place des logos de réseaux ; la valeur
reste en base. Pour revenir à Go :

```bash
docker compose --profile php rm -sf tiklinks-php
```

```bash
docker compose up -d
```

La copie `avant-go` contient les empreintes des mots de passe et les secrets 2FA :
supprime-la une fois la bascule validée.

## API

### Pages publiques
- `GET /` : Page d'accueil
- `GET /u/:username` : Page publique d'un utilisateur
- `GET /register` : Page d'inscription
- `GET /login` : Page de connexion
- `GET /totp` : Page de vérification 2FA
- `GET /admin` : Panneau d'administration (auth requis)

Les requêtes `POST` exigent l'en-tête `X-TikLinks: 1`.

### API REST
- `GET /api/me` : profil, liens et vidéos du membre connecté (JSON)
- `GET /api/public/:username` : profil public d'un membre (JSON, liens actifs uniquement)
- `POST /api/register` : Inscription
- `POST /api/login` : Connexion
- `POST /api/verify_totp` : Vérification 2FA
- `POST /api/logout` : Déconnexion
- `POST /api/save_profile` : Sauvegarde du profil
- `POST /api/add_link` : Ajout d'un lien
- `POST /api/delete_link` : Suppression d'un lien
- `POST /api/toggle_link` : Activation/désactivation d'un lien
- `POST /api/add_video` : Ajout d'une vidéo (URL de réseau libre uniquement)
- `POST /api/delete_video` : Suppression d'une vidéo
- `POST /api/change_password` : Changement de mot de passe
- `POST /api/generate_totp` : Génération d'une clé 2FA
- `POST /api/enable_totp` : Activation de la 2FA
- `POST /api/save_admin_photo` : Photo de l'administration
- `POST /api/disable_totp` : Désactivation de la 2FA