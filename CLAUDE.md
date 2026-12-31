# PlaceBudget : conventions du dépôt

Application web en Go qui lit les factures déposées, en déduit les garanties et prévient par e-mail avant leur fin. Open source, auto-hébergeable.

## À lire avant toute modification

- `docs/decisions.md` : arbitrages et questions ouvertes. **Prime sur les autres documents.**
- `docs/spec-v1.md` : référence fonctionnelle.
- `docs/architecture.md` et `docs/chiffrement.md`.

## Méthode

- Un ticket à la fois, dans l'ordre de `docs/plan-v1.md`. Rien hors V1, même petit.
- Quand la spec est muette, on **demande**, et on note la question dans `docs/decisions.md`. On n'invente pas.
- Chaque migration est réversible, sinon on explique pourquoi.
- Toute nouvelle dépendance se justifie dans la PR.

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
- Les fichiers ne transitent jamais par le rôle `web` en production.
- Aucun secret dans le dépôt. Toute variable d'environnement est documentée dans `.env.example`.
- **Ce dépôt sera public** : pas de prix, de client, d'infrastructure de placebudget.fr ni de donnée personnelle, y compris dans les tickets.
