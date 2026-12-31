# PlaceBudget

Déposez une facture ou un ticket : PlaceBudget en extrait l'achat, calcule les garanties applicables et vous prévient par e-mail avant qu'elles se terminent.

> **En construction.** Le programme démarre, mais ne fait encore rien d'utile. Le plan est dans les [tickets](../../issues), par épopée.

Application open source, à héberger soi-même. **Aucun fournisseur n'est imposé** : vous choisissez où vont vos fichiers et qui lit vos factures.

| Brique | Au choix |
| --- | --- |
| Fichiers | Dossier local, S3 et compatibles, WebDAV (Nextcloud…), SFTP, Dropbox, Google Drive, OneDrive |
| Lecture des factures | Aucune (saisie à la main), Mistral, ou toute API compatible OpenAI, y compris un modèle local avec Ollama |
| E-mails | N'importe quel serveur SMTP |

Les fichiers sont chiffrés avant d'être confiés au stockage, quel qu'il soit.

## Lancer le programme

Avec Docker seul, depuis un clone neuf :

```sh
docker compose up
```

Le premier démarrage télécharge les images et compile : il est plus long que les suivants. Ensuite :

| Adresse | Contenu |
| --- | --- |
| `http://localhost:8080/healthz` | L'application, qui répond 200 |
| `http://localhost:8025` | Mailpit, qui retient tous les e-mails : aucun ne part vraiment |

PostgreSQL tourne à côté, joignable avec `docker compose exec postgres psql -U placebudget`.

Cet environnement sert au développement, pas à héberger PlaceBudget pour de vrai.

### Commandes

| Commande | Effet |
| --- | --- |
| `make up` | Lance tout, comme `docker compose up` |
| `make test` | Lance les tests, avec une base PostgreSQL à part |
| `make lint` | Contrôle la mise en forme et le code |
| `make migrate` | Applique les migrations de la base de développement (il n'y en a pas encore) |

Elles n'ont besoin que de Docker et de `make`. Après une modification du code : `docker compose restart app`.

`scripts/check.sh` lance tous les contrôles de la CI, avec Go et Docker installés. Il vérifie aussi qu'un clone neuf démarre, ce qui prend quelques minutes.

### Données de développement

Créées au premier démarrage, jamais dans Git :

- `data/files/` : le dossier des fichiers déposés ;
- `data/root.key` : la clé racine, tirée au hasard ;
- un volume Docker pour la base.

La clé et la base vont ensemble : sans la première, les données chiffrées de la seconde sont illisibles. Pour repartir de zéro, supprimez les deux :

```sh
docker compose down --volumes
rm -rf data
```

### Sans Docker

Avec Go 1.25 ou plus récent :

```sh
go run ./cmd/placebudget
```

### Configuration

La configuration se lit dans l'environnement. Toutes les variables sont décrites dans [.env.example](.env.example).

## Documentation

- [Spécification fonctionnelle V1](docs/spec-v1.md)
- [Architecture](docs/architecture.md)
- [Modules](docs/modules.md)
- [Chiffrement](docs/chiffrement.md)
- [Plan](docs/plan-v1.md)
- [Décisions et questions ouvertes](docs/decisions.md)
- [Conventions du dépôt](CLAUDE.md)

## Contribuer

Bugs, idées, connecteurs : voir [CONTRIBUTING.md](CONTRIBUTING.md). Une faille se signale en privé : [SECURITY.md](SECURITY.md).

## Licence

[AGPL-3.0](LICENSE). Vous pouvez utiliser, modifier et héberger PlaceBudget. Si vous proposez une version modifiée en ligne, vous devez en publier le code.
