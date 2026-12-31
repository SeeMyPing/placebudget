# Modules

PlaceBudget ne dépend d'aucun fournisseur. Ce qui parle à l'extérieur est une brique que l'administrateur choisit par configuration.

## Les briques

| Brique | V1 | Par défaut | Ensuite |
| --- | --- | --- | --- |
| Stockage | `local`, `s3`, `webdav`, `sftp`, `dropbox`, `drive`, `onedrive` | `local` | Tout ce que rclone sait faire, à la demande |
| Lecture des factures | `none`, `mistral`, `openai` (toute API compatible) | `none` | |
| Notifications | `smtp` | `smtp` | Webhook, ntfy |
| Clé racine | `file` | `file` | Coffre-fort externe |
| Connexion | Mot de passe et double authentification | | OpenID Connect |

**La base reste PostgreSQL.** Ce n'est pas un fournisseur : c'est un logiciel libre, disponible partout. En gérer une seconde doublerait les requêtes, les migrations et les tests.

## Règles

- **Un choix par instance**, fait par l'administrateur. Un utilisateur ne branche pas son propre Dropbox en V1.
- **Tout est compilé dans le binaire.** Pas d'extension chargée à chaud : une seule image, rien à installer en plus.
- **L'installation par défaut n'a besoin d'aucun compte extérieur**, sauf un serveur SMTP pour les alertes.
- **Une configuration incomplète empêche le démarrage**, avec le nom de la variable en cause.
- `placebudget doctor` essaie chaque brique pour de vrai : écrire, relire et effacer un fichier, interroger le moteur de lecture, envoyer un e-mail de test.
- **Même suite de tests pour toutes les implémentations d'une brique.** Si elle passe, la brique est utilisable.

## Stockage

`local` est écrit dans le projet. Les autres passent par [rclone](https://rclone.org), écrit en Go et sous licence MIT, intégré comme bibliothèque. Un essai du 31/12/2026 avec rclone 1.76.1 donne un binaire de 26 Mo, sans dépendance système, avec six connecteurs.

L'interface est volontairement minuscule, pour que tous les stockages la respectent : écrire, lire, supprimer, lister. Pas de lien signé, pas de métadonnées, pas de renommage.

- Les noms sont opaques, en minuscules et sans caractère spécial : Dropbox, par exemple, ne distingue pas les majuscules.
- Le stockage ne reçoit que du contenu chiffré.
- rclone n'est importé que par `internal/modules/storage`, à une version figée.

**Dropbox, Drive et OneDrive** demandent une autorisation dans un navigateur. L'administrateur crée sa propre application chez le fournisseur : les identifiants partagés de rclone ne sont pas une base fiable, et ceux de Google Drive sont en cours de retrait. Le jeton obtenu est renouvelé régulièrement : il est conservé en base, chiffré, pas dans un fichier.

**Changer de stockage** : chaque document sait où il se trouve. `placebudget storage migrate` copie les fichiers vers le nouveau stockage, vérifie chacun, puis bascule. L'application reste utilisable.

## Lecture des factures

| Choix | Où va la facture |
| --- | --- |
| `none` | Nulle part. Les champs sont saisis à la main |
| `mistral` | Chez Mistral, en clair |
| `openai` | À l'adresse configurée, en clair. Elle peut être celle d'un modèle local (Ollama, par exemple) : la facture ne sort alors pas de chez vous |

L'interface indique toujours aux utilisateurs où part leur facture. La qualité dépend du modèle : une commande la mesure sur un jeu de factures fictives.

## Ajouter une brique

1. Implémenter l'interface dans un nouveau dossier de `internal/modules/`.
2. L'inscrire dans la liste des choix, avec ses variables d'environnement et leur contrôle.
3. Faire passer la suite de tests commune.
4. La documenter ici et dans `.env.example`.
