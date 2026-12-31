# Modules

PlaceBudget ne dépend d'aucun fournisseur. Ce qui parle à l'extérieur est une brique que l'administrateur choisit par configuration.

## Les briques

| Brique | V1 | Par défaut | Ensuite |
| --- | --- | --- | --- |
| Stockage | `local`, `s3`, `webdav`, `sftp`, `dropbox`, `drive`, `onedrive` | `local` | D'autres connecteurs, à la demande |
| Lecture des factures | `none`, `mistral`, `openai` (toute API compatible) | `none` | |
| Notifications | `smtp` | `smtp` | Webhook, ntfy |
| Clé racine | `file` | `file` | Coffre-fort externe |
| Connexion | Mot de passe, plus une double authentification facultative : e-mail, application ou passkey | | OpenID Connect |
| SMS, pour la double authentification | | Aucun | `ovh`, `twilio` |

**La base reste PostgreSQL.** Ce n'est pas un fournisseur : c'est un logiciel libre, disponible partout. En gérer une seconde doublerait les requêtes, les migrations et les tests.

## Règles

- **Un choix par instance**, fait par l'administrateur. Un utilisateur ne branche pas son propre Dropbox en V1.
- **Tout est compilé dans le binaire.** Pas d'extension chargée à chaud : une seule image, rien à installer en plus.
- **L'installation par défaut n'a besoin d'aucun compte extérieur**, sauf un serveur SMTP pour les alertes.
- **Une configuration incomplète empêche le démarrage**, avec le nom de la variable en cause.
- `placebudget doctor` essaie chaque brique pour de vrai : écrire, relire et effacer un fichier, interroger le moteur de lecture, envoyer un e-mail de test.
- **Même suite de tests pour toutes les implémentations d'une brique.** Si elle passe, la brique est utilisable.

## Stockage

**Un connecteur par fournisseur**, écrit dans le projet, dans son propre dossier. Chacun parle directement à l'API du fournisseur, avec la bibliothèque standard quand c'est raisonnable.

L'interface est volontairement minuscule, pour que tous les stockages la respectent : écrire, lire, supprimer, lister. Pas de lien signé, pas de métadonnées, pas de renommage.

- L'écriture rend une référence, conservée avec le document : Google Drive, par exemple, désigne un fichier par un numéro et accepte deux fichiers du même nom.
- Les noms sont opaques, en minuscules et sans caractère spécial : tous les fournisseurs ne distinguent pas les majuscules.
- Le stockage ne reçoit que du contenu chiffré.
- Panne passagère, quota atteint et accès refusé sont trois erreurs communes à tous les connecteurs.

| Connecteur | Accès demandé | Essais |
| --- | --- | --- |
| `local` | Un dossier | CI |
| `s3` | Un préfixe dans un bucket | CI, serveur S3 libre |
| `webdav` | Un dossier | CI, serveur Nextcloud |
| `sftp` | Un dossier | CI, serveur OpenSSH |
| `dropbox` | Le dossier de l'application | CI, faux serveur ; vrai compte à la main |
| `drive` | Les seuls fichiers créés par l'application | CI, faux serveur ; vrai compte à la main |
| `onedrive` | Le dossier de l'application | CI, faux serveur ; vrai compte à la main |

**Dropbox, Drive et OneDrive** demandent une autorisation dans un navigateur. Cette partie est commune aux trois. L'administrateur crée sa propre application chez le fournisseur. Le jeton obtenu est conservé en base, chiffré, et renouvelé automatiquement.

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
