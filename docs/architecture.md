# Architecture

## Un seul programme

Monolithe modulaire en Go : un binaire, une image, une base PostgreSQL. `APP_ROLE` choisit ce que fait le processus.

| Rôle | placebudget.fr (Scaleway) | Auto-hébergement |
| --- | --- | --- |
| `web` | Conteneur serverless public | |
| `worker` | Conteneur serverless, réveillé par une file | |
| `cron` | Conteneur serverless, déclenché chaque jour | |
| `all` | | Un seul conteneur qui fait les trois |
| `migrate` | Tâche lancée avant chaque déploiement | Au démarrage de `all` |

Les routes `/internal/*` n'existent que dans `worker` et `cron`, et exigent un jeton. Dans `all`, elles n'existent pas : tout se passe dans le processus.

## Organisation du code

```
cmd/placebudget/      point d'entrée, choix du rôle
internal/
  platform/           config, base, journaux, HTTP, horloge
  crypto/             clés, chiffrement des champs et des documents
  accounts/           comptes, sessions, double authentification
  spaces/             espaces, membres, invitations, isolation
  documents/          dépôt, contrôle, doublons
  extraction/         moteurs de lecture, contrôle des champs lus
  assets/             biens, catégories
  coverages/          calcul des garanties
  alerts/             rappels, récapitulatif, plafonds
  mail/               envoi et suivi
  jobs/               tâches de fond
  entitlements/       ce qu'un espace a le droit de faire
  web/                pages, templates, fichiers statiques
migrations/           goose
```

- Un paquet n'importe un autre domaine que par ses fonctions publiques, jamais par ses tables. Un test vérifie les dépendances autorisées.
- `pgx` et `sqlc` pour la base, `html/template` et HTMX pour les pages, `slog` pour les journaux. Pas de framework, pas d'ORM, pas de SPA.
- Toute dépendance nouvelle se justifie dans la PR.

## Ce qui change selon l'hébergement

Chaque élément est une interface avec deux implémentations.

| Interface | placebudget.fr | Auto-hébergement |
| --- | --- | --- |
| `RootKey` | Gestionnaire de clés Scaleway | Fichier |
| `ObjectStore` | Object Storage (S3) | Dossier local, ou tout service S3 |
| `JobWaker` | File Scaleway | Le processus interroge la base |
| `Mailer` | API Scaleway TEM | SMTP |
| `Extractor` | Mistral | Mistral avec sa propre clé, ou aucun |
| `Entitlements` | Droits reçus du portail | Tout est permis |

Le dossier local passe par des URL signées de l'application : le navigateur chiffre et envoie de la même façon dans les deux cas.

## Tâches de fond

La table `jobs` fait foi. Une tâche est inscrite **dans la même transaction** que la donnée qui la crée. La file Scaleway ne porte que le signal de réveil, sans donnée : un message perdu ou reçu deux fois ne change rien. La tâche quotidienne reprend ce qui traîne.

## Isolation des espaces

Trois barrières : l'espace actif et l'appartenance vérifiés à chaque requête ; chaque requête SQL sur une donnée d'espace prend `space_id` en paramètre ; la clé de chiffrement est celle de l'espace. Un test parcourt toutes les routes et vérifie qu'un membre d'un autre espace reçoit une 404.

## Lien avec le portail d'abonnement

Le portail de placebudget.fr est une autre application, dans un dépôt privé. Il gère l'abonnement et le paiement, et n'a accès **ni aux documents, ni aux clés, ni à la base** de celle-ci.

Il dispose d'une seule porte : une API interne pour créer un espace, inviter son propriétaire et fixer ses droits (`actif`, `lecture seule`, quotas). Cette API est désactivée par défaut.

L'application ne sait rien des prix ni des moyens de paiement. **Un abonnement échu passe l'espace en lecture seule : consulter et exporter restent possibles.**
