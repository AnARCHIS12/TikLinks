<?php
// Configuration principale de l’application

/**
 * Retourne le domaine courant.
 */
define('BASE_URL', $_SERVER['HTTP_HOST']);

/**
 * Tableau contenant les paramètres de configuration.
 * Ajoutez ici vos propres options.
 */
$CONFIG = [
    'debug' => true,
];

/**
 * Récupère une valeur depuis le tableau de configuration.
 * @param string $key La clé à récupérer.
 * @return mixed|null Valeur correspondante ou null si la clé n’existe pas.
 */
function getConfig(string $key)
{
    global $CONFIG;
    return $CONFIG[$key] ?? null;
}
?>