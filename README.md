# TikLinks

<p align="center">
  <img src="docs/assets/logo.png" alt="TikLinks" width="320">
</p>

> Memgastigata ligopaĝo orientita al liberaj retoj: Go-servilo, Vue 3-interfaco, SQLite-datumbazo.<br>
> La interfaco mem estas ankoraŭ nur en la franca.

![statut](docs/assets/badges/statut.svg) ![pile](docs/assets/badges/pile.svg) ![docker](docs/assets/badges/docker.svg) ![licence](docs/assets/badges/licence.svg)

**Esperanto** • [Français](docs/i18n/README.fr.md) • [English](docs/i18n/README.en.md) • [Español](docs/i18n/README.es.md)

## Rapida komenco

```bash
docker compose up -d
```

Poste malfermu `http://localhost:4242`. La datumoj estas en la Docker-volumo `tiklinks-data`.

Aŭ kun la publika bildo:

```bash
docker run -d --name tiklinks -p 4242:4242 -v tiklinks-data:/data liberchat/tiklinks:latest
```

## Transiro de la PHP-versio

Ekzistanta instalaĵo per Docker Compose migras memstare, sur la sama volumo:

```bash
git pull
```

```bash
docker compose up -d
```

- Antaŭ la unua transpreno, la datumbazo estas kopiita kiel `linkdata.sqlite.avant-go-<dato>`. Se la kopio malsukcesas, la servo ne startas.
- Kontoj, pasvortoj, 2FA-sekretoj, profiloj, ligoj kaj malnovaj adresoj `index.php?u=kaŝnomo` estas konservitaj. Oni devas denove ensaluti.
- La kopio enhavas la pasvortajn haketojn kaj la 2FA-sekretojn: forigu ĝin post validigo de la transiro. Ĝi ne anstataŭas eksteran sekurkopion.
- La publika bildo `liberchat/tiklinks:latest` enhavas la Go-version (`amd64` kaj `arm64`). Instalaĵo kreita per `docker run` migras per `docker pull liberchat/tiklinks:latest` kaj poste relanĉo de la ujo kun la sama volumo. La lasta PHP-bildo restas disponebla kiel `liberchat/tiklinks:php-8.3.36`.

Neniam uzu `docker compose down -v`: tio forigas la datumojn.
Reveno al PHP kaj detaloj: [dokumentaro de la Go-servilo (en la franca)](docs/server.md).

## Funkcioj

| Kampo | Enhavo |
|---|---|
| Kontoj | Registriĝo, ensaluto, ŝanĝo de pasvorto, dufaktora aŭtentigo TOTP kun loke generita QR-kodo |
| Profilo | Montrata nomo, biografio, avataro, profilligo, aparta foto por administrado |
| Ligoj | 200 por konto, ordigo, aktivigo kaj malaktivigo, elekto de piktogramo |
| Piktogramoj | Emblemoj de la Fediverso kaj de Bluesky (AT Protocol) unue, loka Font Awesome, fora bildo |
| Videoj | 100 por konto; proprietaj retoj estas rifuzitaj por novaj aldonoj |
| Etosoj | CyberPunk, Punk, Artiste, Vaporwave, Minimaliste, Perso (koloroj kaj fonbildo) |
| Interfaco | En la franca, adaptita al poŝtelefono |

## Ekrankopioj

### Hejmpaĝo

![Hejmpaĝo](docs/assets/screenshots/home.png)

### Publika paĝo

![Publika paĝo](docs/assets/screenshots/public.png)

### Administrado de ligoj

![Administrado de ligoj](docs/assets/screenshots/admin.png)

### Sur poŝtelefono

![Sur poŝtelefono](docs/assets/screenshots/mobile.png)

## Agordo

| Variablo | Rolo |
|---|---|
| `TIKLINKS_PORT` | Pordo publikigita de Docker Compose (4242) |
| `TIKLINKS_SITE_URL` | Publika adreso. Kun `https://`, la kuketoj postulas HTTPS; lasu malplena por loka aliro per HTTP |
| `TIKLINKS_TRUSTED_PROXIES` | Adreso de la retperanto antaŭ TikLinks. Difinu ĝin malantaŭ retperanto, alie ĉiuj dividas la samajn limojn de provoj |
| `TIKLINKS_DATA_DIR` | Dosierujo de la datumoj (`/data`, alie `tiklinks-data/`) |
| `TIKLINKS_DB_PATH` | Plena vojo de la SQLite-datumbazo |
| `PORT`, `TIKLINKS_BIND` | Pordo kaj aŭskulta adreso, ekster Docker Compose |

```bash
TIKLINKS_SITE_URL=https://liens.example.org docker compose up -d
```

## Sen Docker

Bezonoj: Go 1.26 aŭ pli nova, C-tradukilo, Node.js kaj npm.

```bash
(cd frontend && npm ci && npm run build)
```

```bash
(cd backend && go build -o tiklinks ./cmd/tiklinks && ./tiklinks)
```

## Adresoj

| Adreso | Paĝo |
|---|---|
| `/` | Hejmo |
| `/register` | Registriĝo |
| `/login` | Ensaluto |
| `/admin` | Administrado (ensaluto necesa) |
| `/u/{kaŝnomo}` | Publika paĝo |

La malnovaj adresoj `?u=` kaj `?action=` alidirektas al ĉi tiuj paĝoj.

## Sekureco

- Pasvortoj haketitaj per bcrypt, kongruaj kun la kontoj de la PHP-versio
- Pretigitaj SQL-petoj
- Kontrolo de la origino kaj de dediĉita kaplinio kontraŭ transretejaj petoj
- Seancaj kuketoj `HttpOnly`, sekurecpolitiko de la enhavo
- Limigo de provoj
- Neniu CDN: piktogramoj kaj interfaco servataj loke

## Kongrueco

| Celo | Stato |
|---|---|
| Docker Compose | Migrado de PHP provita sur testa volumo |
| Sen Docker, Linux | Subtenata |
| Publika bildo `liberchat/tiklinks:latest` | Publikigita, `amd64` kaj `arm64` |

## Strukturo

```
backend/        Go-servilo (API kaj liverado de la interfaco)
frontend/       Interfaco Vue 3
assets/         Piktogramoj kaj emblemoj de la aplikaĵo
docker/         Dockerfile kaj Compose-servoj
docs/           Dokumentaro, tradukoj kaj ekrankopioj
legacy/php/     Malnova PHP-versio kaj ĝiaj testoj
compose.yaml    Enirejo de Docker Compose
```

## Malnova PHP-versio

Ĝi restas en la deponejo por ebligi revenon. Unue haltigu la Go-servon:

```bash
docker compose stop tiklinks
```

```bash
docker compose --profile php up -d --build tiklinks-php
```

Sekureca ĝisdatigo de la 21-a de oktobro 2026: la kritikaj vundeblecoj CVE-2026-109618 kaj CVE-2026-109619 koncernas la PHP-motoron. `legacy/php/Dockerfile` uzas `php:8.3.36-cli-alpine`, korektitan version. Sen Docker necesas PHP 8.2.35, 8.3.36, 8.4.27, 8.5.12 aŭ pli nova. [Oficiala averto](https://www.php.net/index.php#2026-10-21-5).

Kun `php -S`, ĝisdatigu `legacy/php/index.php`: la antaŭaj versioj permesis elŝuti la ĵurnalon de la datumbazo (`.sqlite-wal`) kiam ĝi estis en la dosierujo de la retejo.

## Kontribui

Antaŭ ol proponi ŝanĝon:

```bash
(cd frontend && npm test)
```

```bash
(cd backend && go test ./...)
```

La Go-testo postulas C-tradukilon. Por la PHP-versio:

```bash
TIKLINKS_DB_PATH=/tmp/tiklinks-test.sqlite php legacy/php/tests/security_test.php
```

## Permesilo

MIT, vidu [LICENSE](LICENSE). La emblemoj de `assets/icons/net/` havas propran [atribuon](assets/icons/net/LICENSE.md).

> Konsilo: metu la adreson `/u/via-kaŝnomo` en la biografion de viaj retoj.

## Vojmapo de la migrado

La migrado al Go kaj Vue.js estas priskribita en la dosierujo **docs/roadmap** (en la franca), verkita antaŭ la reverkado:

- [`docs/roadmap/README.md`](docs/roadmap/README.md): enkonduko al la vojmapo
- [`docs/roadmap/plan.md`](docs/roadmap/plan.md): taskoj, kreotaj aŭ ŝanĝotaj dosieroj, dependecoj

Planitaj etapoj:

1. Analizo kaj distranĉo de la ekzistanta PHP-kodo.
2. Arkitekturo de la Go-servilo (Gin, traktiloj, servoj).
3. Realigo de la REST-API kaj migrado de la PHP-funkcioj (`normalizeSiteUrl`, `assetUrl`, `qrSvg` ktp.).
4. Starigo de la Vue.js-projekto kun Vite kaj integrado de la interfacaj eroj.
5. Unuopaj kaj funkciaj testoj (Go testing, Vitest, Cypress).
6. CI/CD kaj disvolvado per Docker.
