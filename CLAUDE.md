# PlaceBudget : conventions du dépôt

Application web en Go qui lit les factures déposées, en déduit les garanties et prévient par e-mail avant leur fin. Open source, à héberger soi-même, sans fournisseur imposé.

## À lire avant toute modification

- `docs/decisions.md` : arbitrages et questions ouvertes. **Prime sur les autres documents.**
- `docs/spec-v1.md` : référence fonctionnelle.
- `docs/architecture.md`, `docs/modules.md` et `docs/chiffrement.md`.

## Méthode

- Un ticket à la fois, dans l'ordre de `docs/plan-v1.md`. Rien hors V1, même petit.
- Quand la spec est muette, on **demande**, et on note la question dans `docs/decisions.md`. On n'invente pas.
- Chaque migration est réversible, sinon on explique pourquoi.
- Toute nouvelle dépendance se justifie dans la PR.
- `scripts/check.sh` lance tous les contrôles, ici comme en CI. Un nouveau contrôle s'ajoute dans ce script.

## Langues

- Code, identifiants, commentaires, commits : **anglais**.
- Interface et `docs/` : **français**.

## Style

- Des fonctions courtes, des noms explicites, la bibliothèque standard d'abord.
- La logique métier vit dans son paquet de domaine, pas dans les handlers HTTP.
- Erreurs enveloppées avec leur contexte (`%w`), jamais ignorées.
- Des commentaires qui expliquent le *pourquoi*. Des tests nommés comme des phrases.
- Montants en centimes (`int64`), jamais en `float`. Dates d'achat et de garantie sans heure.

## Règles de sécurité

- Toute requête SQL sur une donnée d'espace prend `space_id` en paramètre.
- Une donnée listée comme chiffrée dans `docs/chiffrement.md` n'est jamais écrite en clair : ni en base, ni sur disque, ni dans un journal, ni dans un message d'erreur.
- Tout chiffrement passe par `internal/crypto`. Aucun autre paquet n'importe `crypto/aes` ou `crypto/cipher`.
- Un fichier déposé n'est jamais écrit en clair sur disque, même temporairement.
- Aucun secret dans le dépôt. Toute variable d'environnement est documentée dans `.env.example`.
- **Ce dépôt est public** : aucune donnée personnelle ni détail d'une instance réelle, y compris dans les tickets.

## Modules

- Ce qui parle à un service extérieur est une brique de `internal/modules/`, derrière une interface. Le reste du code ne nomme aucun fournisseur.
- Une implémentation nouvelle passe la suite de tests commune à sa brique.
- L'installation par défaut fonctionne sans aucun compte chez un fournisseur.
