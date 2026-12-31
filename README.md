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

Avec Go 1.25 ou plus récent :

```sh
go run ./cmd/placebudget
```

`http://localhost:8080/healthz` répond alors 200.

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
