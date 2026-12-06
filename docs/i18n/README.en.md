# TikLinks

<p align="center">
  <img src="../../docs/assets/logo.png" alt="TikLinks" width="320">
</p>

> Self-hosted link page geared towards free networks: Go server, Vue 3 interface, SQLite database.<br>
> The interface itself is currently available in French only.

![statut](../../docs/assets/badges/statut.svg) ![pile](../../docs/assets/badges/pile.svg) ![docker](../../docs/assets/badges/docker.svg) ![licence](../../docs/assets/badges/licence.svg)

[Esperanto](../../README.md) • [Français](README.fr.md) • **English** • [Español](README.es.md)

## Quickstart

```bash
docker compose up -d
```

Then open `http://localhost:4242`. Data lives in the `tiklinks-data` Docker volume.

Or with the public image:

```bash
docker run -d --name tiklinks -p 4242:4242 -v tiklinks-data:/data liberchat/tiklinks:latest
```

## Moving from the PHP version

An existing Docker Compose installation migrates by itself, on the same volume:

```bash
git pull
```

```bash
docker compose up -d
```

- Before the first takeover, the database is copied to `linkdata.sqlite.avant-go-<date>`. If the copy fails, the service does not start.
- Accounts, passwords, 2FA secrets, profiles, links and old `index.php?u=nickname` addresses are kept. Users have to sign in again.
- The copy contains password hashes and 2FA secrets: delete it once the switch is validated. It does not replace an external backup.
- The public image `liberchat/tiklinks:latest` contains the Go version (`amd64` and `arm64`). An installation created with `docker run` migrates with `docker pull liberchat/tiklinks:latest`, then by restarting the container with the same volume. The last PHP image remains available as `liberchat/tiklinks:php-8.3.36`.

Never use `docker compose down -v`: it deletes the data.
Going back to PHP and details: [Go server documentation (in French)](../../docs/server.md).

## Features

| Area | Content |
|---|---|
| Accounts | Sign up, sign in, password change, TOTP two-factor authentication with locally generated QR code |
| Profile | Display name, bio, avatar, profile link, separate administration photo |
| Links | 200 per account, ordering, enabling and disabling, icon choice |
| Icons | Fediverse and Bluesky (AT Protocol) logos first, local Font Awesome, remote image |
| Videos | 100 per account; proprietary networks are refused for new additions |
| Themes | CyberPunk, Punk, Artiste, Vaporwave, Minimaliste, Perso (colours and background image) |
| Interface | In French, adapted to mobile |

## Screenshots

### Home page

![Home page](../../docs/assets/screenshots/home.png)

### Public page

![Public page](../../docs/assets/screenshots/public.png)

### Link management

![Link management](../../docs/assets/screenshots/admin.png)

### On mobile

![On mobile](../../docs/assets/screenshots/mobile.png)

## Configuration

| Variable | Purpose |
|---|---|
| `TIKLINKS_PORT` | Port published by Docker Compose (4242) |
| `TIKLINKS_SITE_URL` | Public address. With `https://`, cookies require HTTPS; leave empty for local HTTP access |
| `TIKLINKS_TRUSTED_PROXIES` | Address of the proxy in front of TikLinks. Set it behind a proxy, otherwise everyone shares the same attempt limits |
| `TIKLINKS_DATA_DIR` | Data directory (`/data`, otherwise `tiklinks-data/`) |
| `TIKLINKS_DB_PATH` | Full path of the SQLite database |
| `PORT`, `TIKLINKS_BIND` | Port and listening address, outside Docker Compose |

```bash
TIKLINKS_SITE_URL=https://liens.example.org docker compose up -d
```

## Without Docker

Requirements: Go 1.26 or newer, a C compiler, Node.js and npm.

```bash
(cd frontend && npm ci && npm run build)
```

```bash
(cd backend && go build -o tiklinks ./cmd/tiklinks && ./tiklinks)
```

## Addresses

| Address | Page |
|---|---|
| `/` | Home |
| `/register` | Sign up |
| `/login` | Sign in |
| `/admin` | Administration (sign-in required) |
| `/u/{nickname}` | Public page |

The old `?u=` and `?action=` addresses redirect to these pages.

## Security

- Passwords hashed with bcrypt, compatible with PHP version accounts
- Prepared SQL statements
- Origin check and dedicated header against cross-site requests
- `HttpOnly` session cookies, content security policy
- Attempt rate limiting
- No CDN: icons and interface served locally

## Compatibility

| Target | Status |
|---|---|
| Docker Compose | Migration from PHP tried on a test volume |
| Without Docker, Linux | Supported |
| Public image `liberchat/tiklinks:latest` | Published, `amd64` and `arm64` |

## Layout

```
backend/        Go server (API and interface delivery)
frontend/       Vue 3 interface
assets/         Application icons and logos
docker/         Dockerfile and Compose services
docs/           Documentation, translations and screenshots
legacy/php/     Old PHP version and its tests
compose.yaml    Docker Compose entry point
```

## Old PHP version

It stays in the repository for rollback. Stop the Go service first:

```bash
docker compose stop tiklinks
```

```bash
docker compose --profile php up -d --build tiklinks-php
```

Security update of 21 October 2026: the critical vulnerabilities CVE-2026-109618 and CVE-2026-109619 affect the PHP engine. `legacy/php/Dockerfile` uses `php:8.3.36-cli-alpine`, a fixed version. Without Docker, PHP 8.2.35, 8.3.36, 8.4.27, 8.5.12 or newer is required. [Official advisory](https://www.php.net/index.php#2026-10-21-5).

With `php -S`, update `legacy/php/index.php`: earlier versions let anyone download the database journal (`.sqlite-wal`) when it was inside the site directory.

## Contributing

Before proposing a change:

```bash
(cd frontend && npm test)
```

```bash
(cd backend && go test ./...)
```

The Go test requires a C compiler. For the PHP version:

```bash
TIKLINKS_DB_PATH=/tmp/tiklinks-test.sqlite php legacy/php/tests/security_test.php
```

## License

MIT, see [LICENSE](../../LICENSE). The logos in `assets/icons/net/` have their own [attribution](../../assets/icons/net/LICENSE.md).

> Tip: put the `/u/yournickname` address in the bio of your networks.

## Migration roadmap

The migration to Go and Vue.js is described in the **docs/roadmap** directory (in French), written before the rewrite:

- [`docs/roadmap/README.md`](../../docs/roadmap/README.md): introduction to the roadmap
- [`docs/roadmap/plan.md`](../../docs/roadmap/plan.md): tasks, files to create or change, dependencies

Planned steps:

1. Analysis and breakdown of the existing PHP code.
2. Go server architecture (Gin, handlers, services).
3. REST API implementation and migration of the PHP functions (`normalizeSiteUrl`, `assetUrl`, `qrSvg`, etc.).
4. Vue.js project setup with Vite and integration of interface components.
5. Unit and functional tests (Go testing, Vitest, Cypress).
6. CI/CD and Docker deployment.
