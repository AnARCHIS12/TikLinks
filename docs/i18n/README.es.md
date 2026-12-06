# TikLinks

<p align="center">
  <img src="../../docs/assets/logo.png" alt="TikLinks" width="320">
</p>

> Página de enlaces autoalojada y orientada a las redes libres: servidor Go, interfaz Vue 3, base SQLite.<br>
> La interfaz en sí solo existe por ahora en francés.

![statut](../../docs/assets/badges/statut.svg) ![pile](../../docs/assets/badges/pile.svg) ![docker](../../docs/assets/badges/docker.svg) ![licence](../../docs/assets/badges/licence.svg)

[Esperanto](../../README.md) • [Français](README.fr.md) • [English](README.en.md) • **Español**

## Inicio rápido

```bash
docker compose up -d
```

Después abre `http://localhost:4242`. Los datos están en el volumen Docker `tiklinks-data`.

O con la imagen pública:

```bash
docker run -d --name tiklinks -p 4242:4242 -v tiklinks-data:/data liberchat/tiklinks:latest
```

## Paso desde la versión PHP

Una instalación existente con Docker Compose migra sola, en el mismo volumen:

```bash
git pull
```

```bash
docker compose up -d
```

- Antes de la primera adopción, la base se copia como `linkdata.sqlite.avant-go-<fecha>`. Si la copia falla, el servicio no arranca.
- Se conservan cuentas, contraseñas, secretos 2FA, perfiles, enlaces y las antiguas direcciones `index.php?u=apodo`. Hay que volver a iniciar sesión.
- La copia contiene los hashes de las contraseñas y los secretos 2FA: bórrala una vez validado el cambio. No sustituye una copia de seguridad externa.
- La imagen pública `liberchat/tiklinks:latest` contiene la versión Go (`amd64` y `arm64`). Una instalación creada con `docker run` migra con `docker pull liberchat/tiklinks:latest` y volviendo a lanzar el contenedor con el mismo volumen. La última imagen PHP sigue disponible como `liberchat/tiklinks:php-8.3.36`.

No uses nunca `docker compose down -v`: borra los datos.
Vuelta a PHP y detalles: [documentación del servidor Go (en francés)](../../docs/server.md).

## Funciones

| Ámbito | Contenido |
|---|---|
| Cuentas | Registro, inicio de sesión, cambio de contraseña, doble autenticación TOTP con código QR generado localmente |
| Perfil | Nombre visible, biografía, avatar, enlace de perfil, foto de administración aparte |
| Enlaces | 200 por cuenta, orden, activación y desactivación, elección del icono |
| Iconos | Logotipos del Fediverso y de Bluesky (AT Protocol) destacados, Font Awesome local, imagen remota |
| Vídeos | 100 por cuenta; las redes privativas se rechazan en las nuevas incorporaciones |
| Temas | CyberPunk, Punk, Artiste, Vaporwave, Minimaliste, Perso (colores e imagen de fondo) |
| Interfaz | En francés, adaptada al móvil |

## Capturas

### Página de inicio

![Página de inicio](../../docs/assets/screenshots/home.png)

### Página pública

![Página pública](../../docs/assets/screenshots/public.png)

### Gestión de enlaces

![Gestión de enlaces](../../docs/assets/screenshots/admin.png)

### En el móvil

![En el móvil](../../docs/assets/screenshots/mobile.png)

## Configuración

| Variable | Función |
|---|---|
| `TIKLINKS_PORT` | Puerto publicado por Docker Compose (4242) |
| `TIKLINKS_SITE_URL` | Dirección pública. Con `https://`, las cookies exigen HTTPS; déjala vacía para un acceso local por HTTP |
| `TIKLINKS_TRUSTED_PROXIES` | Dirección del proxy situado delante de TikLinks. Defínela detrás de un proxy; si no, todo el mundo comparte los mismos límites de intentos |
| `TIKLINKS_DATA_DIR` | Carpeta de datos (`/data`, si no `tiklinks-data/`) |
| `TIKLINKS_DB_PATH` | Ruta completa de la base SQLite |
| `PORT`, `TIKLINKS_BIND` | Puerto y dirección de escucha, fuera de Docker Compose |

```bash
TIKLINKS_SITE_URL=https://liens.example.org docker compose up -d
```

## Sin Docker

Requisitos: Go 1.26 o posterior, un compilador de C, Node.js y npm.

```bash
(cd frontend && npm ci && npm run build)
```

```bash
(cd backend && go build -o tiklinks ./cmd/tiklinks && ./tiklinks)
```

## Direcciones

| Dirección | Página |
|---|---|
| `/` | Inicio |
| `/register` | Registro |
| `/login` | Inicio de sesión |
| `/admin` | Administración (requiere sesión) |
| `/u/{apodo}` | Página pública |

Las antiguas direcciones `?u=` y `?action=` redirigen a estas páginas.

## Seguridad

- Contraseñas cifradas con bcrypt, compatibles con las cuentas de la versión PHP
- Consultas SQL preparadas
- Control del origen y de una cabecera dedicada contra las peticiones entre sitios
- Cookies de sesión `HttpOnly`, política de seguridad del contenido
- Limitación de intentos
- Sin CDN: iconos e interfaz servidos localmente

## Compatibilidad

| Destino | Estado |
|---|---|
| Docker Compose | Migración desde PHP probada en un volumen de prueba |
| Sin Docker, Linux | Admitido |
| Imagen pública `liberchat/tiklinks:latest` | Publicada, `amd64` y `arm64` |

## Estructura

```
backend/        Servidor Go (API y entrega de la interfaz)
frontend/       Interfaz Vue 3
assets/         Iconos y logotipos de la aplicación
docker/         Dockerfile y servicios Compose
docs/           Documentación, traducciones y capturas
legacy/php/     Antigua versión PHP y sus pruebas
compose.yaml    Punto de entrada de Docker Compose
```

## Antigua versión PHP

Permanece en el repositorio para poder volver atrás. Detén primero el servicio Go:

```bash
docker compose stop tiklinks
```

```bash
docker compose --profile php up -d --build tiklinks-php
```

Actualización de seguridad del 21 de octubre de 2026: las vulnerabilidades críticas CVE-2026-109618 y CVE-2026-109619 afectan al motor PHP. `legacy/php/Dockerfile` usa `php:8.3.36-cli-alpine`, versión corregida. Sin Docker se necesita PHP 8.2.35, 8.3.36, 8.4.27, 8.5.12 o posterior. [Aviso oficial](https://www.php.net/index.php#2026-10-21-5).

Con `php -S`, actualiza `legacy/php/index.php`: las versiones anteriores permitían descargar el diario de la base (`.sqlite-wal`) cuando estaba en la carpeta del sitio.

## Contribuir

Antes de proponer un cambio:

```bash
(cd frontend && npm test)
```

```bash
(cd backend && go test ./...)
```

La prueba de Go exige un compilador de C. Para la versión PHP:

```bash
TIKLINKS_DB_PATH=/tmp/tiklinks-test.sqlite php legacy/php/tests/security_test.php
```

## Licencia

MIT, ver [LICENSE](../../LICENSE). Los logotipos de `assets/icons/net/` tienen su propia [atribución](../../assets/icons/net/LICENSE.md).

> Consejo: pon la dirección `/u/tuapodo` en la biografía de tus redes.

## Hoja de ruta de la migración

La migración a Go y Vue.js se describe en la carpeta **docs/roadmap** (en francés), redactada antes de la reescritura:

- [`docs/roadmap/README.md`](../../docs/roadmap/README.md): introducción a la hoja de ruta
- [`docs/roadmap/plan.md`](../../docs/roadmap/plan.md): tareas, archivos que crear o modificar, dependencias

Etapas previstas:

1. Análisis y división del código PHP existente.
2. Arquitectura del servidor Go (Gin, handlers, servicios).
3. Implementación de la API REST y migración de las funciones PHP (`normalizeSiteUrl`, `assetUrl`, `qrSvg`, etc.).
4. Creación del proyecto Vue.js con Vite e integración de los componentes de interfaz.
5. Pruebas unitarias y funcionales (Go testing, Vitest, Cypress).
6. CI/CD y despliegue con Docker.
