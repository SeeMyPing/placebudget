# Contribuer

Merci de votre intérêt. Tickets et PR en français ou en anglais.

*English speakers are welcome: issues and pull requests can be written in English. Code, comments and commits are in English, documentation and interface are in French.*

## Avant de coder

- **Une question ou une idée ?** Passez par les [discussions](https://github.com/SeeMyPing/placebudget/discussions).
- **Un bug ou un connecteur ?** Ouvrez un ticket avec le modèle prévu.
- **Une faille ?** [Signalement privé](SECURITY.md), jamais de ticket public.
- **Un changement important ?** Attendez un accord sur le ticket : la V1 a un [périmètre volontairement étroit](docs/spec-v1.md).

Les tickets `good first issue` et `connecteur` sont de bons points de départ.

## Proposer un changement

1. Dupliquez le dépôt et créez une branche.
2. Lisez [CLAUDE.md](CLAUDE.md) : ce sont les conventions du projet, pour les humains comme pour les agents.
3. Lancez `scripts/check.sh` : ce sont les contrôles de la CI.
4. Ouvrez une PR qui règle un seul sujet et cite son ticket.

Chaque PR demande une CI verte et l'accord du mainteneur. Elle est fusionnée en un seul commit, qui reprend son titre.

## Ajouter un connecteur

Tout est dans [docs/modules.md](docs/modules.md). En bref : un dossier, une interface, la suite de tests commune, un guide de configuration.

## Des agents travaillent ici

Une partie du code est écrite puis relue par des agents d'IA, sur des tickets choisis par le mainteneur. Un humain relit et fusionne tout. Les conversations de ces tickets et de ces PR sont verrouillées, pour que personne ne puisse donner d'instruction aux agents. Pour réagir, ouvrez une discussion.

Vous pouvez utiliser un assistant pour votre PR : vous restez responsable de chaque ligne.

## Licence

Le projet est sous [AGPL-3.0](LICENSE). En proposant un changement, vous acceptez qu'il soit distribué sous cette même licence et vous confirmez avoir le droit de le proposer. Vous gardez vos droits d'auteur ; il n'y a rien à signer.

## Respect

Critiquez les idées, pas les personnes. Le mainteneur peut supprimer un message, fermer une conversation ou bloquer un compte qui rend l'endroit désagréable. Un abus se signale avec le bouton « Report content » de GitHub.
