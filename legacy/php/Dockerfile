# Contexte de construction : la racine du dépôt. Seuls les fichiers nommés entrent
# dans l'image, jamais de base ni de copie.
FROM php:8.3.36-cli-alpine

WORKDIR /var/www/html

COPY legacy/php/index.php legacy/php/.htaccess ./
COPY assets/ ./assets

RUN mkdir -p /data \
    && chown -R www-data:www-data /data /var/www/html

ENV TIKLINKS_DATA_DIR=/data

USER www-data

EXPOSE 4242

CMD ["php", "-S", "0.0.0.0:4242", "index.php"]
