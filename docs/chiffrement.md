# Chiffrement

**Statut : modèle validé (N-05).**

## En bref

- Chaque espace a sa propre clé. Les documents et les informations parlantes d'un bien sont chiffrés avant d'être stockés.
- Le document est chiffré **par l'application avant d'être confié au stockage**. Dossier local, S3 ou Dropbox : le stockage ne le voit jamais en clair.
- Le serveur peut déchiffrer. C'est nécessaire pour lire la facture et envoyer les alertes. Ce n'est donc **pas** du chiffrement de bout en bout, et on ne le prétend pas.
- La clé racine est un fichier, à sauvegarder à part. Un coffre-fort externe pourra le remplacer plus tard.

## Contre quoi on se protège

| Situation | Protégé ? | Ce que l'attaquant obtient |
| --- | --- | --- |
| Vol d'une copie ou d'une sauvegarde de la base | Oui | Adresses e-mail, dates, catégories. Ni documents, ni désignations, ni montants, ni vendeurs |
| Stockage exposé, copié ou lu par son fournisseur | Oui | Des fichiers chiffrés, sans nom lisible |
| Erreur de code qui mélange deux espaces | En partie | Une valeur recopiée d'un autre espace est refusée au déchiffrement. Une page qui demande la clé du mauvais espace reste possible : le contrôle d'accès reste la première barrière |
| Vol de la base **et** de l'accès à la clé racine | Non | Tout. Une sauvegarde qui contient à la fois la base et la clé racine ne protège donc de rien |
| Application en marche compromise | Non | Tout ce qu'elle peut déchiffrer |
| Exploitant de l'instance malveillant | Non | Il contrôle le code et l'accès aux clés |
| Moteur de lecture extérieur, s'il y en a un | Non | La facture en clair. Aucun envoi avec `none` ou un modèle local |

## Pourquoi pas de bout en bout

Seul l'utilisateur aurait la clé. Conséquences pour ce produit :

- la lecture automatique de la facture, première capacité de la V1, exigerait quand même de l'ouvrir côté serveur ;
- un e-mail d'alerte ne pourrait plus nommer le bien ;
- un mot de passe oublié ferait perdre toutes les factures ;
- partager un espace demanderait un échange de clés entre membres.

Qui veut n'avoir à faire confiance à personne peut héberger sa propre instance : c'est la réponse du projet à ce besoin.

## Pourquoi pas dans le navigateur

Le serveur détient les clés de toute façon : chiffrer dans le navigateur n'empêcherait que le stockage de lire les fichiers, ce que le chiffrement par l'application fait déjà. Et cela imposerait HTTPS sur chaque réseau local, du code JavaScript sensible, et un envoi direct que tous les stockages ne permettent pas.

## Hiérarchie des clés

```
Clé racine              un fichier, hors de la base
  └─ protège  Clé d'espace              une par espace, versionnée
                ├─ chiffre  les champs de l'espace
                └─ protège  Clé de document    une par fichier, utilisée une seule fois
  └─ protège  Clé d'empreinte           une par espace, jamais remplacée
  └─ protège  Clé de compte             une par compte (secret de double authentification)
  └─ protège  Clé d'instance            une seule (jetons d'accès aux stockages)
```

« Protège » : la clé du dessous est stockée en base, chiffrée par celle du dessus. Seule la clé racine n'est jamais en base.

- **Interface `RootKey`** : `Wrap` et `Unwrap`, plus l'identifiant de la clé. Une implémentation en V1, `file`. Le reste du code ne connaît que cette interface.
- **Cache** : une clé d'espace déchiffrée reste en mémoire 5 minutes au plus, pour rester rapide même avec un coffre-fort externe. Jamais sur disque, jamais dans un journal.
- **Clé racine indisponible** : les pages qui affichent des données chiffrées répondent 503, les tâches sont retentées. Rien n'est écrit en clair en secours.

## Format

AES-256-GCM, bibliothèque standard de Go. Aucune primitive maison, aucune dépendance cryptographique, sauf Argon2id (`golang.org/x/crypto`) pour les mots de passe.

```
octet 0      version du format (1)
octets 1-4   version de la clé
octets 5-16  nonce aléatoire
suite        données chiffrées, puis étiquette d'authentification de 16 octets
```

Les **données associées** lient chaque valeur à sa place : version du format, table, colonne, identifiant de l'espace, identifiant de la ligne. Une valeur recopiée ailleurs ne se déchiffre pas.

## Ce qui est chiffré

| Donnée | Traitement |
| --- | --- |
| Fichier déposé | Clé de document |
| Nom du fichier, résultat de la lecture (brut et structuré) | Clé d'espace |
| Bien : désignation, marque, modèle, numéro de série, vendeur, montant | Clé d'espace |
| Couverture : interlocuteur, notes | Clé d'espace |
| Nom de l'espace | Clé d'espace |
| Empreinte du fichier, pour détecter les doublons | HMAC-SHA-256 avec la clé d'empreinte de l'espace |
| Secret de double authentification | Clé de compte |
| Numéro de téléphone (code par SMS) | Clé de compte |
| Code reçu par e-mail ou SMS | HMAC-SHA-256 avec la clé de compte : un code de six chiffres se devinerait à partir d'une simple empreinte |
| Passkey | Clé publique, **en clair** : elle ne permet pas de se connecter |
| Jeton d'accès au stockage (Dropbox, Drive, OneDrive) | Clé d'instance |
| Mot de passe | Argon2id |
| Jetons de session, d'invitation, de réinitialisation ; codes de secours | Empreinte SHA-256 de valeurs aléatoires d'au moins 128 bits |
| Adresse e-mail | **En clair** : sert à se connecter et à écrire |
| Dates d'achat et de fin, catégorie, statuts, pays, taille du fichier | **En clair** : la tâche quotidienne cherche les échéances de tous les espaces |

Conséquence : la liste des biens est triée et filtrée par l'application, pas par SQL, pour les champs chiffrés. Un espace compte quelques centaines de biens au plus.

Les e-mails envoyés ne sont pas conservés, seulement leur type, leur destinataire et leur statut.

## Dépôt d'un document

1. Le navigateur envoie le fichier à l'application.
2. Elle contrôle **en mémoire** la taille, le type réel et l'empreinte. Un fichier refusé ou en double n'est jamais stocké.
3. Elle crée la clé du document, chiffre, et confie le résultat au stockage sous un nom opaque.
4. Une tâche de fond déchiffre en mémoire et appelle le moteur de lecture, s'il y en a un.

Aucune version en clair ne touche le disque, même temporairement.

## Lecture d'un document

Après contrôle de l'accès, l'application lit le stockage, déchiffre et renvoie le fichier en `Cache-Control: no-store`. Le document ne s'ouvre jamais comme une page du site : type imposé, politique de sécurité de contenu qui interdit tout script.

**HTTPS est recommandé, pas imposé.** Sur un réseau local en HTTP, l'application fonctionne, mais le mot de passe et les factures circulent en clair sur ce réseau. Elle l'écrit au démarrage.

## Export du compte

L'archive ZIP est produite au fil du téléchargement : chaque document est déchiffré puis envoyé. Aucune archive n'est stockée.

## Rotation, suppression, perte

- **Clé racine** : on protège à nouveau toutes les clés avec la nouvelle. Les données ne bougent pas.
- **Clé d'espace** : une nouvelle version sert aux écritures, l'ancienne reste lisible, une tâche rechiffre peu à peu. Commande d'administration, pas de rotation automatique en V1.
- **Suppression d'un espace** : ses clés, ses lignes et ses fichiers sont effacés. Les sauvegardes de la base contiennent encore les clés protégées jusqu'à leur expiration : la durée de conservation des sauvegardes est donc le vrai délai d'effacement, et elle est annoncée.
- **Clé racine perdue** : toutes les données chiffrées sont perdues, sans recours. L'installation l'écrit noir sur blanc, et une commande vérifie que la clé sauvegardée ouvre bien la base.

## Journaux

Aucune clé, aucun jeton, aucun contenu déchiffré. Les types Go qui portent un secret s'affichent `[masqué]` dans `slog` et `fmt`, et un test le vérifie.

## Ce qu'on peut dire aux utilisateurs

- Oui : « Vos factures sont chiffrées avant d'être stockées, avec une clé propre à votre espace. »
- Oui : « Pour lire votre facture, cette instance la transmet à [moteur configuré]. »
- Non : « Chiffrement de bout en bout », « L'administrateur ne peut pas lire vos données ».
