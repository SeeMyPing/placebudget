# Chiffrement

**Statut : proposition à valider (N-05).** Rien n'est codé avant cette validation.

## En bref

- Chaque espace a sa propre clé. Les documents et les informations parlantes d'un bien sont chiffrés avant d'être stockés.
- Le document est chiffré **dans le navigateur** : le stockage de fichiers ne le voit jamais en clair.
- Le serveur peut déchiffrer. C'est nécessaire pour lire la facture et envoyer les alertes. Ce n'est donc **pas** du chiffrement de bout en bout, et on ne le prétend pas.
- La clé racine est dans le gestionnaire de clés de Scaleway sur placebudget.fr, dans un fichier sur une instance auto-hébergée.

## Contre quoi on se protège

| Situation | Protégé ? | Ce que l'attaquant obtient |
| --- | --- | --- |
| Vol d'une copie ou d'une sauvegarde de la base | Oui | Adresses e-mail, dates, catégories. Ni documents, ni désignations, ni montants, ni vendeurs |
| Bucket exposé ou copié | Oui | Des fichiers chiffrés, sans nom lisible |
| Erreur de code qui mélange deux espaces | En partie | Une valeur recopiée d'un autre espace est refusée au déchiffrement. Une page qui demande la clé du mauvais espace reste possible : le contrôle d'accès reste la première barrière |
| Vol de la base **et** de l'accès à la clé racine | Non | Tout |
| Application en marche compromise | Non | Ce qu'elle peut déchiffrer. L'accès à la clé racine se coupe à distance |
| Exploitant de l'instance malveillant | Non | Il contrôle le code et l'accès aux clés |
| Mistral (lecture de la facture) | Non | La facture en clair, le temps du traitement |

## Pourquoi pas de bout en bout

Seul l'utilisateur aurait la clé. Conséquences pour ce produit :

- la lecture automatique de la facture, première capacité de la V1, exigerait quand même de l'envoyer en clair à un serveur ;
- un e-mail d'alerte ne pourrait plus nommer le bien ;
- un mot de passe oublié ferait perdre toutes les factures ;
- partager un espace demanderait un échange de clés entre membres.

Qui veut n'avoir à faire confiance à personne peut héberger sa propre instance : c'est la réponse du projet à ce besoin.

## Hiérarchie des clés

```
Clé racine              gestionnaire de clés Scaleway, ou fichier (auto-hébergement)
  └─ protège  Clé d'espace              une par espace, versionnée
                ├─ chiffre  les champs de l'espace
                └─ protège  Clé de document    une par fichier, utilisée une seule fois
  └─ protège  Clé d'empreinte           une par espace, jamais remplacée
  └─ protège  Clé de compte             une par compte (secret de double authentification)
```

« Protège » : la clé du dessous est stockée en base, chiffrée par celle du dessus. Seule la clé racine n'est jamais en base.

- **Interface `RootKey`** : `Wrap` et `Unwrap`, plus l'identifiant de la clé. Deux implémentations, `scaleway` et `file`. Le reste du code ne connaît que cette interface.
- **Cache** : une clé d'espace déchiffrée reste en mémoire 5 minutes au plus, pour ne pas appeler le gestionnaire de clés à chaque page. Jamais sur disque, jamais dans un journal.
- **Panne du gestionnaire de clés** : les pages qui affichent des données chiffrées répondent 503, les tâches sont retentées. Rien n'est écrit en clair en secours.

## Format

AES-256-GCM, bibliothèque standard de Go et WebCrypto. Aucune primitive maison, aucune dépendance cryptographique, sauf Argon2id (`golang.org/x/crypto`) pour les mots de passe.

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
| Mot de passe | Argon2id |
| Jetons de session, d'invitation, de réinitialisation ; codes de secours | Empreinte SHA-256 de valeurs aléatoires d'au moins 128 bits |
| Adresse e-mail | **En clair** : sert à se connecter et à écrire |
| Dates d'achat et de fin, catégorie, statuts, pays, taille du fichier | **En clair** : la tâche quotidienne cherche les échéances de tous les espaces |

Conséquence : la liste des biens est triée et filtrée par l'application, pas par SQL, pour les champs chiffrés. Un espace compte quelques centaines de biens au plus.

Les e-mails envoyés ne sont pas conservés, seulement leur type, leur destinataire et leur statut.

## Dépôt d'un document

1. Le navigateur annonce le type et la taille. Le serveur crée le document et sa clé, puis renvoie la clé et une URL d'envoi signée de courte durée.
2. Le navigateur chiffre le fichier (WebCrypto) et l'envoie au stockage.
3. Il confirme. Le worker télécharge, déchiffre **en mémoire**, contrôle le type réel, la taille et l'empreinte, puis appelle le moteur de lecture.
4. Un fichier qui ne se déchiffre pas est refusé et supprimé.

Donner la clé d'un document à qui peut déjà lire ce document ne lui apprend rien. Elle ne sert que pour ce fichier.

## Lecture d'un document

Après contrôle de l'accès, le serveur renvoie la clé du document et une URL de lecture signée. Le navigateur télécharge, déchiffre et affiche. La réponse qui porte la clé est en `Cache-Control: no-store`.

Deux obligations en découlent :

- **HTTPS partout**, `localhost` excepté : sans lui, le navigateur désactive WebCrypto. Une instance auto-hébergée sur un réseau local doit donc avoir un certificat.
- **Politique de sécurité de contenu stricte** : aucun script tiers, aucun script en ligne. Le document déchiffré ne s'ouvre jamais comme une page du site.

## Export du compte

L'archive est assemblée par le navigateur : il déchiffre les documents un par un et crée le ZIP. Aucune archive en clair n'est stockée côté serveur.

## Rotation, suppression, perte

- **Clé racine** : on protège à nouveau toutes les clés avec la nouvelle. Les données ne bougent pas.
- **Clé d'espace** : une nouvelle version sert aux écritures, l'ancienne reste lisible, une tâche rechiffre peu à peu. Commande d'administration, pas de rotation automatique en V1.
- **Suppression d'un espace** : ses clés, ses lignes et ses fichiers sont effacés. Les sauvegardes de la base contiennent encore les clés protégées jusqu'à leur expiration : la durée de conservation des sauvegardes est donc le vrai délai d'effacement, et elle est annoncée.
- **Clé racine perdue** : toutes les données chiffrées sont perdues, sans recours. L'installation l'écrit noir sur blanc, et une commande vérifie que la clé sauvegardée ouvre bien la base.

## Journaux

Aucune clé, aucun jeton, aucun contenu déchiffré. Les types Go qui portent un secret s'affichent `[masqué]` dans `slog` et `fmt`, et un test le vérifie.

## Ce qu'on peut dire aux utilisateurs

- Oui : « Vos factures sont chiffrées avant d'être stockées, avec une clé propre à votre espace. »
- Oui : « Pour lire votre facture, nous la transmettons à Mistral, en Europe. »
- Non : « Chiffrement de bout en bout », « Nous ne pouvons pas lire vos données ».

## À vérifier avant de coder

Chez Scaleway : prix et quotas du gestionnaire de clés, prise en charge des données associées, protection contre la suppression d'une clé, journal des accès, droits limités à l'usage d'une seule clé. Ce que l'on sait : il produit des clés de données et chiffre en AES-256-GCM.
