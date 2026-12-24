# Changelog

## 1.0.2 - 2026-12-24

- Protection anti-indexation intégrée par défaut : route `/robots.txt` (`Disallow: /`), en-tête HTTP `X-Robots-Tag: noindex, nofollow, noarchive, nosnippet` et balise HTML `<meta name="robots">`.

## 1.0.1 - 2026-12-23

- Vérification anti-robot (ALTCHA) à l'inscription, servie par TikLinks, sans service extérieur. Active dès que le site est en HTTPS ; `TIKLINKS_CAPTCHA=off` la désactive.

## 1.0.0 - 2026-12-23

Première version publiée de TikLinks en Go et Vue 3.

- Interface en espéranto, français, anglais et espagnol, avec un sélecteur sur chaque page. Le choix est mémorisé ; l'espéranto est la langue d'accueil.
- Messages d'erreur du serveur traduits eux aussi.
- Barre d'administration adaptée aux petits écrans.
- Numéro de version affiché sur la page d'accueil.
- Réécriture de la version PHP, avec reprise automatique des comptes et des données.
