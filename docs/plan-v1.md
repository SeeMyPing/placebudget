# Plan V1

Les tickets GitHub font foi pour le détail et l'avancement. Ce document donne l'ordre et le pourquoi.

## Trois jalons

1. **Socle et chiffrement.** Rien n'est stocké avant que le chiffrement soit écrit et relu : le rajouter après obligerait à migrer des données réelles.
2. **Produit.** Déposer, lire, calculer, alerter, exporter.
3. **Ouverture.** Auto-hébergement, lien avec le portail d'abonnement, publication du code.

Chemin le plus court vers une démonstration : socle, chiffrement, comptes, espaces, dépôt, lecture factice, biens.

## Épopées et tickets

`manuel` : à faire par un humain. `sensible` : relecture humaine obligatoire.

### Jalon 1. Socle et chiffrement

**Socle** (#1) : Un dépôt où l'on peut coder, tester et livrer sans surprise.

| Ticket | Dépend de | |
| --- | --- | --- |
| #13 Squelette Go et rôles | — |  |
| #14 CI et contrôles | #13 |  |
| #15 Environnement local | #13 |  |
| #16 Base de données et migrations | #13, #14, #15 |  |
| #17 Tâches de fond | #16 |  |
| #18 Pages, sécurité HTTP et journaux | #13, #14 |  |

**Chiffrement** (#2) : Le modèle de `docs/chiffrement.md`, terminé et relu avant de stocker la moindre donnée.

| Ticket | Dépend de | |
| --- | --- | --- |
| #19 Vérifier le gestionnaire de clés Scaleway | — | manuel |
| #20 Chiffrement des valeurs | #14 | sensible |
| #21 Clé racine dans un fichier | #20 | sensible |
| #22 Clé racine chez Scaleway | #19, #21 | sensible |
| #23 Clés d'espace, de compte et d'empreinte | #21, #16 | sensible |
| #24 Documents chiffrés dans le navigateur | #20, #18 | sensible |
| #25 Rotation des clés | #23, #17 | sensible |
| #26 Relecture de sécurité du chiffrement | #22, #23, #24 | manuel |

**Comptes et connexion** (#3) : Remplace ce que Django fournissait. Code sensible : relecture humaine obligatoire.

| Ticket | Dépend de | |
| --- | --- | --- |
| #28 Inscription et vérification de l'adresse | #16, #18, #27 | sensible |
| #29 Connexion et sessions | #28 | sensible |
| #30 Mot de passe oublié et changement d'adresse | #29 | sensible |
| #31 Double authentification par application | #29, #23 | sensible |
| #27 Envoi des e-mails | #17 |  |

**Espaces et partage** (#4) : L'espace est la racine de toutes les données. L'isolation est la règle de sécurité numéro un.

| Ticket | Dépend de | |
| --- | --- | --- |
| #32 Espaces, appartenance et isolation | #29, #23, #26 | sensible |
| #33 Invitations et membres | #32 | sensible |
| #34 Droits d'un espace | #32 |  |

### Jalon 2. Produit

**Dépôt de documents** (#5) : Déposer un PDF ou une photo depuis un ordinateur ou un téléphone.

| Ticket | Dépend de | |
| --- | --- | --- |
| #35 Stockage des fichiers | #15, #18 |  |
| #36 Dépôt depuis le navigateur | #35, #24, #34 |  |
| #37 Contrôle du document | #36, #17 |  |
| #38 Consulter et supprimer un document | #37 |  |
| #39 Photos HEIC | #37 |  |

**Lecture des factures** (#6) : Pré-remplir la fiche sans jamais inventer une valeur.

| Ticket | Dépend de | |
| --- | --- | --- |
| #40 Moteur de lecture et contrôle des champs | #37 |  |
| #41 Moteur Mistral | #40 |  |
| #43 Écran de relecture | #40, #42 |  |
| #44 Mesurer la qualité de lecture | #41 |  |

**Biens et garanties** (#7) : Répondre en un écran : suis-je couvert, par qui, jusqu'à quand.

| Ticket | Dépend de | |
| --- | --- | --- |
| #42 Catégories et biens | #32 |  |
| #45 Calcul des garanties | #42 |  |
| #46 Garanties manuelles et corrections | #45 |  |
| #47 Liste et fiche des biens | #46, #38 |  |

**Alertes** (#8) : Prévenir à temps, sans jamais lasser.

| Ticket | Dépend de | |
| --- | --- | --- |
| #48 Programmation des rappels | #46 |  |
| #49 Envoi, récapitulatif et plafond | #48, #27 |  |
| #50 Destinataires et report | #49 |  |

**Export et effacement** (#9) : Chacun peut partir avec ses données, et elles disparaissent vraiment.

| Ticket | Dépend de | |
| --- | --- | --- |
| #51 Export du compte | #47 |  |
| #52 Suppression d'un espace et d'un compte | #51, #33 |  |

### Jalon 3. Ouverture

**Auto-hébergement** (#10) : Installer PlaceBudget en un quart d'heure, et ne pas perdre ses données.

| Ticket | Dépend de | |
| --- | --- | --- |
| #53 Image et `docker compose` d'installation | #50, #52 |  |
| #54 Guide d'installation, sauvegarde et mise à jour | #53 |  |

**Ce dont placebudget.fr a besoin** (#11) : Les points d'accroche, sans rien qui parle de prix ou d'infrastructure.

| Ticket | Dépend de | |
| --- | --- | --- |
| #55 API pour le portail d'abonnement | #34, #33 | sensible |
| #56 File Scaleway et e-mails TEM | #17, #27 |  |

**Ouverture du code** (#12) : Rendre le dépôt public sans regret.

| Ticket | Dépend de | |
| --- | --- | --- |
| #57 Licence et règles de contribution | #14 |  |
| #58 Revue avant publication | #57, #54, #55 | manuel |

## Travailler avec l'usine à PR

- Un ticket ne reçoit l'étiquette `agent` que lorsque ses dépendances sont fusionnées.
- Les tickets `manuel` ne la reçoivent jamais.
- Une PR issue d'un ticket `sensible` est relue ligne à ligne par un humain, même si la relecture automatique est favorable.
- Quand le dépôt sera public, n'importe qui pourra commenter : ne confier à l'usine que des tickets écrits par l'équipe, conversation verrouillée.
