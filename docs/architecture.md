# Architecture

## Un seul programme

Monolithe modulaire en Go : un binaire, une image, une base PostgreSQL. L'installation normale tient en deux conteneurs, l'application et sa base.

`APP_ROLE` choisit ce que fait le processus.

| Rôle | Usage |
| --- | --- |
| `all` | Par défaut : pages, tâches de fond et planification dans un seul processus. Applique les migrations au démarrage |
| `web`, `worker` | Pour séparer les pages des tâches de fond, ou lancer plusieurs exemplaires |
| `migrate` | Applique les migrations puis s'arrête, quand les rôles sont séparés |

Avec des rôles séparés et le stockage local, `web` et `worker` doivent partager le même volume.

## Organisation du code

```
cmd/placebudget/      point d'entrée, choix du rôle, commandes d'administration
internal/
  platform/           config, base, journaux, HTTP, horloge
  crypto/             clés, chiffrement des champs et des documents
  accounts/           comptes, sessions, double authentification
  spaces/             espaces, membres, invitations, isolation
  documents/          dépôt, contrôle, doublons
  extraction/         contrôle des champs lus
  assets/             biens, catégories
  coverages/          calcul des garanties
  alerts/             rappels, récapitulatif, plafonds
  jobs/               tâches de fond et planification
  web/                pages, templates, fichiers statiques
  modules/            briques interchangeables, une par sous-dossier
    storage/          local, s3, webdav, sftp, dropbox, drive, onedrive
    reader/           none, mistral, openai
    notify/           smtp
    rootkey/          file
migrations/           goose
```

- Un paquet n'importe un autre domaine que par ses fonctions publiques, jamais par ses tables. L'accès aux tables vit dans un sous-paquet, réservé à son domaine.
- Un domaine ne connaît que l'interface d'une brique, jamais une implémentation. Seul `cmd/placebudget` les assemble.
- Les tests de `internal/architecture` vérifient ces règles, et que le chiffrement reste dans `internal/crypto`.
- `pgx` et `sqlc` pour la base, `html/template` et HTMX pour les pages, `slog` pour les journaux. Pas de framework, pas d'ORM, pas de SPA.

Les briques, leurs implémentations et la façon d'en ajouter une sont dans [modules.md](modules.md).

## Le trajet d'un fichier

Le navigateur envoie le fichier à l'application, qui le contrôle, le chiffre, puis le confie au stockage. La lecture fait le chemin inverse.

Passer par l'application donne **le même parcours pour tous les stockages** : les liens d'envoi direct n'existent pas partout, et chacun a ses propres règles. Le coût est du trafic et de la mémoire, acceptables pour des fichiers de 20 Mo au plus. Le nombre d'envois simultanés est limité.

## Tâches de fond

La table `jobs` fait foi, sans file de messages externe. Une tâche est inscrite **dans la même transaction** que la donnée qui la crée. Un `worker` interroge la base et prend les tâches sous verrou.

La planification quotidienne est interne : aucun cron à configurer. Elle ne s'exécute qu'une fois par jour même avec plusieurs processus, et rattrape un passage manqué au redémarrage.

## Isolation des espaces

Trois barrières : l'espace actif et l'appartenance vérifiés à chaque requête ; chaque requête SQL sur une donnée d'espace prend `space_id` en paramètre ; la clé de chiffrement est celle de l'espace. Un test parcourt toutes les routes et vérifie qu'un membre d'un autre espace reçoit une 404.

## Et un service hébergé, plus tard ?

Rien n'est construit pour cela. Trois choix, utiles de toute façon, laissent la porte ouverte : les espaces sont isolés et ont chacun leur clé, les processus ne gardent aucun état, et chaque dépendance extérieure est derrière une interface.
