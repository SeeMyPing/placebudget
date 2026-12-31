# Plan V1

Les tickets GitHub font foi pour le détail et l'avancement. Ce document donne l'ordre et le pourquoi.

## Quatre jalons

1. **Socle et chiffrement.** Rien n'est stocké avant que le chiffrement soit écrit et relu : le rajouter après obligerait à migrer des données réelles.
2. **Produit.** Déposer, stocker où l'on veut, lire, calculer, alerter, exporter.
3. **Ouverture.** Installation, guides, publication du code.
4. **Après la V1.** Des briques en plus. Rien n'y bloque la V1.

Chemin le plus court vers une démonstration : socle, chiffrement, comptes, espaces, stockage local, dépôt, lecture factice, biens. Les autres stockages et moteurs de lecture s'ajoutent ensuite sans toucher au reste.

## Épopées et tickets

`manuel` : à faire par un humain. `sensible` : relecture humaine obligatoire.

### Jalon 1. Socle et chiffrement

**Socle** (#1) : Un dépôt où l'on peut coder, tester et livrer sans surprise.

| Ticket | Dépend de | |
| --- | --- | --- |
| #13 Squelette Go et rôles | — |  |
| #14 Contrôles d'architecture et de dépendances | #13 |  |
| #15 Environnement local | #13 |  |
| #16 Base de données et migrations | #13, #14, #15 |  |
| #17 Tâches de fond | #16 |  |
| #18 Pages, sécurité HTTP et journaux | #13, #14 |  |
| #61 Briques interchangeables | #13, #14 |  |

**Chiffrement** (#2) : Le modèle de `docs/chiffrement.md`, terminé et relu avant de stocker la moindre donnée.

| Ticket | Dépend de | |
| --- | --- | --- |
| #20 Chiffrement des valeurs | #14 | sensible |
| #21 Clé racine dans un fichier | #20, #61 | sensible |
| #23 Clés d'espace, de compte, d'empreinte et d'instance | #21, #16 | sensible |
| #24 Chiffrement des documents | #20, #23 | sensible |
| #25 Rotation des clés | #23, #17 | sensible |
| #26 Relecture de sécurité du chiffrement | #23, #24 | manuel |

**Comptes et connexion** (#3) : Remplace ce que Django fournissait. Code sensible : relecture humaine obligatoire.

| Ticket | Dépend de | |
| --- | --- | --- |
| #28 Inscription et vérification de l'adresse | #16, #18, #27 | sensible |
| #29 Connexion et sessions | #28 | sensible |
| #30 Mot de passe oublié et changement d'adresse | #29 | sensible |
| #31 Double authentification : base et application de codes | #29, #23 | sensible |
| #75 Code par e-mail | #31, #27 | sensible |
| #76 Passkey | #31 | sensible |
| #27 Envoi des e-mails | #17, #61 |  |

**Espaces et partage** (#4) : L'espace est la racine de toutes les données. L'isolation est la règle de sécurité numéro un.

| Ticket | Dépend de | |
| --- | --- | --- |
| #32 Espaces, appartenance et isolation | #29, #23, #26 | sensible |
| #33 Invitations et membres | #32 | sensible |

### Jalon 2. Produit

**Dépôt de documents** (#5) : Déposer un PDF ou une photo depuis un ordinateur ou un téléphone.

| Ticket | Dépend de | |
| --- | --- | --- |
| #36 Dépôt depuis le navigateur | #35, #24, #32 |  |
| #37 Contrôle du document | #36, #17 |  |
| #38 Consulter et supprimer un document | #37 |  |
| #39 Photos HEIC | #37 |  |

**Stockage au choix** (#59) : Mettre ses fichiers où l'on veut, sans rien changer pour l'utilisateur.

| Ticket | Dépend de | |
| --- | --- | --- |
| #35 Stockage des fichiers | #15, #61 |  |
| #62 Connecteur S3 | #35 |  |
| #69 Connecteur WebDAV | #35 |  |
| #70 Connecteur SFTP | #35 |  |
| #63 Autorisation des fournisseurs | #35, #23, #27 | sensible |
| #71 Connecteur Dropbox | #63 |  |
| #72 Connecteur Google Drive | #63 |  |
| #73 Connecteur OneDrive | #63 |  |
| #64 Changer de stockage | #62, #37 |  |

**Lecture des factures** (#6) : Pré-remplir la fiche sans jamais inventer une valeur.

| Ticket | Dépend de | |
| --- | --- | --- |
| #40 Moteur de lecture et contrôle des champs | #37, #61 |  |
| #41 Moteur Mistral | #40 |  |
| #65 Moteur compatible OpenAI | #40 |  |
| #43 Écran de relecture | #40, #42 |  |
| #44 Mesurer la qualité de lecture | #41, #65 |  |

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
| #54 Guide d'installation, sauvegarde et mise à jour | #53, #64, #65 |  |

**Ouverture du code** (#12) : Rendre le dépôt public sans regret.

| Ticket | Dépend de | |
| --- | --- | --- |
| #57 Accueil des contributeurs | #15, #35 |  |
| #58 Revue avant la première version | #57, #54, #75, #76 | manuel |

### Jalon 4. Après la V1

**Briques en plus** (#60) : Élargir les choix une fois la V1 utilisée. Rien ici ne bloque la V1.

| Ticket | Dépend de | |
| --- | --- | --- |
| #66 Connexion par OpenID Connect | #31 | sensible |
| #67 Alertes par webhook et ntfy | #50 |  |
| #68 Clé racine dans un coffre-fort externe | #25 | sensible |
| #77 Code par SMS | #75, #61 | sensible |
| #78 Connecteur SMS OVHcloud | #77 |  |
| #79 Connecteur SMS Twilio | #77 |  |

## Travailler avec l'usine à PR

- **Le mainteneur seul** pose l'étiquette `agent`, ticket par ticket, une fois ses dépendances fusionnées.
- Jamais sur un ticket `manuel`, ni sur un ticket écrit par quelqu'un d'extérieur : son auteur peut le modifier après coup. Le réécrire dans un nouveau ticket.
- Une PR issue d'un ticket `sensible` est relue ligne à ligne par un humain, même si la relecture automatique est favorable.
- L'usine verrouille la conversation des tickets et des PR qu'elle traite. Relire les commentaires déjà présents avant de poser l'étiquette.
