# Décisions et questions ouvertes

Les décisions priment sur la spec.

## Nouveau départ, 31/12/2026

| ID | Sujet | Décision |
| --- | --- | --- |
| N-01 | Stack | Go, en monolithe modulaire. Choix du propriétaire. Pas de microservices : une seule base, une seule équipe. |
| N-02 | Distribution | Application open source, à héberger soi-même. Un service hébergé sera peut-être étudié plus tard : rien n'est construit pour lui. |
| N-03, N-04, N-07 | Portail d'abonnement, conteneurs serverless, vente par espace | **Abandonnés** avec N-02. |
| N-11 | Neutralité | Aucun fournisseur imposé. Stockage, lecture des factures et notifications sont des briques au choix de l'administrateur. Voir [modules.md](modules.md). |
| N-12 | Connecteurs de stockage | Un connecteur par fournisseur, écrit dans le projet. Pas de rclone. Choix du propriétaire. |
| N-05 | Chiffrement | Une clé par espace, documents chiffrés par l'application avant stockage. Limite acceptée : l'administrateur de l'installation peut techniquement tout lire. Voir [chiffrement.md](chiffrement.md). |
| N-06 | Licence | AGPL-3.0 : qui propose une version modifiée en ligne doit publier son code. Les contributions arrivent sous la même licence, sans rien à signer. Conséquence : changer de licence plus tard demanderait l'accord de chaque contributeur. |
| N-08 | Double authentification | Facultative, au choix de chaque personne : code par e-mail, application de codes ou passkey. Le SMS viendra après la V1, avec un connecteur OVH et un Twilio. Remplace D-63 et D-64. |
| N-17 | Développement ouvert | Dépôt et tickets publics. Tout passe par une PR, avec CI verte et accord du mainteneur. Les conversations des tickets et des PR confiés aux agents sont verrouillées. |

Choix techniques qui en découlent :

| ID | Sujet | Choix |
| --- | --- | --- |
| N-13 | Trajet des fichiers | Toujours par l'application : même parcours pour tous les stockages. |
| N-14 | Base | PostgreSQL seulement. |
| N-15 | Portée du choix | Un stockage par instance, pas un par utilisateur. Chaque document note où il se trouve : le choix par espace restera possible. |

## À valider

| ID | Sujet | Proposition |
| --- | --- | --- |
| N-09 | Photos HEIC | Obtenir un JPEG du navigateur si possible, plutôt qu'embarquer une bibliothèque de décodage. À essayer avant de choisir. |
| N-10 | Export | Produit au fil du téléchargement, sans archive stockée. Remplace D-83. |
| N-16 | Langue des messages d'exploitation | Journaux et erreurs de démarrage en anglais, comme le code : ils s'adressent à l'administrateur, pas aux utilisateurs. |
| N-18 | Format du fichier de clé racine | 32 octets aléatoires, en base64 sur une ligne, lisibles par leur seul propriétaire : le texte se copie facilement dans un gestionnaire de mots de passe. L'environnement local crée déjà sa clé ainsi. À confirmer avec #21, qui lira ce fichier. |

## Décisions fonctionnelles reprises

Issues de la première version. Leur numéro est conservé.

| ID | Sujet | Décision |
| --- | --- | --- |
| D-06 | Échec de l'OCR | Message d'erreur à l'utilisateur et log. Pas de relance automatique ni de bouton « relancer » : l'utilisateur redépose le fichier. Un document en échec libère son empreinte (fichier supprimé), pour que le redépôt ne soit pas pris pour un doublon. |
| D-09 | Date de fin | Jour anniversaire : achat le 15/03/2024, garantie légale jusqu'au 15/03/2026. Quand le jour n'existe pas (achat le 29/02), dernier jour du mois (28/02). |
| D-10 | Couvertures | Un justificatif est **optionnel** sur une couverture. L'utilisateur peut modifier la date de fin (voir D-27). |
| D-11 | Bien sans document | Création manuelle autorisée. |
| D-12 | Durées constructeur | 24 mois pour toutes les catégories qui ont une durée, y compris informatique et téléphonie. Mobilier et Autre : aucune. |
| D-13 | Occasion, entre particuliers, étranger | Pas de garantie légale calculée. Le bien reste enregistrable, et l'interface propose d'ajouter une couverture manuelle avec ses propres conditions. |
| D-14 | Rappels | Par défaut : les rappels du tableau de la spec, **puis une alerte de fin (J0)** pour chaque couverture. Légale : J-60, J-30, J-7, J0. Constructeur : J-60, J-30, J0. Complémentaire : J-30, J0. L'utilisateur peut adapter les rappels (D-28, D-78). |
| D-15 | Pas de rattrapage | Un bien ajouté après certaines échéances ne déclenche aucun rappel pour les dates passées : l'utilisateur vient de saisir son bien, il connaît la situation. |
| D-16 | Destinataires | Choisis bien par bien : tous les membres de l'espace (par défaut) ou une sélection de membres. |
| D-17 | Report | Un report ne concerne que l'alerte reportée, pas les suivantes. |
| D-18 | Invitations | L'e-mail du compte qui accepte doit correspondre à l'e-mail invité. Validité : 24 h. |
| D-19 | Suppression d'un espace | Supprime tout l'espace : biens, documents (objets stockés compris), couvertures, alertes, appartenances. **Seul le propriétaire** (`Space.owner`) peut le faire. C'est la seule différence de droits entre membres en V1. |
| D-20 | Doublon | Redirection vers le document existant, suppression de la copie. |
| D-24 | Quitter un espace | Un membre peut quitter l'espace. Le propriétaire ne peut pas : il le supprime ou transfère la propriété à un autre membre. |
| D-26 | Conversion HEIC | Orientation appliquée, toutes les métadonnées EXIF retirées (dont la position GPS), qualité JPEG 95. |
| D-27 | Date de fin d'une couverture calculée | Seule la garantie constructeur est corrigeable. La correction est enregistrée sur le bien et prise en compte par `compute_coverages` : la couverture reste calculée. |
| D-28 | Personnalisation des rappels | Par couverture : 3 rappels au plus, plus l'alerte de fin. Pas de préférence globale par compte. |
| D-29 | Envoi immédiat | J-7 et J0 partent immédiatement. Le récapitulatif du jour D inclut les alertes prévues jusqu'à D+6. |
| D-30 | Plafond atteint | L'alerte est reportée au récapitulatif suivant, sauf si son échéance est passée d'ici là. |
| D-31 | Échec d'envoi | Un seul nouvel essai au passage suivant de la tâche quotidienne, puis statut `failed`, visible sur la fiche du bien. |
| D-32 | Suppression du compte d'un propriétaire | Il doit d'abord transférer la propriété de ses espaces partagés ou les supprimer. |
| D-38 | Premier espace et invitations | Pas d'espace par défaut pour qui s'inscrit avec une invitation en attente : il rejoint l'espace qui l'invite, sans avoir à choisir entre deux espaces. Un compte sans espace (invitation expirée, espace quitté) arrive sur le sélecteur, qui propose d'en créer un. |
| D-39 | URL | Les chemins sont en français (`/espace/`, `/compte/`, `/invitations/…`) : ils font partie de l'interface. Les noms de routes restent en anglais. |
| D-40 | Invitations en attente | Visibles par tous les membres sur la page de l'espace, et annulables par n'importe quel membre (mêmes droits pour tous). |
| D-44 | Retirer un membre | Seul le propriétaire peut retirer un membre, après une page de confirmation. Le propriétaire lui-même ne peut pas être retiré. |
| D-46 | Deux boutons de dépôt | « Prendre une photo » (`capture="environment"`, ouvre l'appareil photo) et « Choisir un fichier » (sans `capture`). Sur Android, `capture` ouvre directement l'appareil photo et empêche de choisir un PDF : un seul champ ne suffisait pas. |
| D-48 | Documents refusés ou en double | Le fichier n'est jamais stocké, la ligne est conservée pour afficher à l'utilisateur le motif ou le lien vers l'original. |
| D-54 | Version du modèle de lecture | Aucune version n'est écrite en dur : le modèle doit être renseigné explicitement pour tout moteur extérieur, et le démarrage refuse une valeur vide ou un alias finissant par `latest`. Les versions datées sont retirées au bout de quelques mois : il faudra la mettre à jour régulièrement. |
| D-55 | Ce que lit le modèle | Le modèle rend chaque valeur sous forme de texte, avec une confiance déclarée. La conversion en dates et en montants et les contrôles de vraisemblance (date future ou très ancienne, montant nul, négatif ou démesuré, catégorie inconnue, code pays invalide) sont faits par nous et abaissent la confiance plutôt que d'accepter la valeur. |
| D-56 | Deux étapes dans le worker | Vérification (`uploaded → checking → verified`) puis lecture (`verified → extracting → extracted/failed`), chacune avec sa prise sous verrou. Un message rejoué après la vérification reprend directement à la lecture, sans rappeler l'OCR si elle est déjà faite. Filet de sécurité : une tâche quotidienne passe en échec les documents abandonnés par un worker planté (délai maximal : un jour). **Adapté par N-13** : la vérification se fait à la réception, seule la lecture reste une tâche de fond. |
| D-58 | Questions toujours posées | État (neuf / occasion), vendeur professionnel ou particulier, pays d'achat : jamais lus sur le document, toujours demandés, avec la réponse la plus courante déjà cochée. Le pays reprend celui du vendeur quand il a été lu, sinon FR. |
| D-61 | Enregistrement auprès du fabricant | L'écran de relecture rappelle que certaines garanties constructeur ne courent qu'après l'enregistrement du produit sur le site de la marque (spec, « Garantie constructeur »). |
| D-62 | Pays d'achat | Saisi en code à deux lettres (FR, DE…), comme aujourd'hui. |
| D-65 | Mistral | Les conditions de rétention ont été validées par le propriétaire pour son usage. Le moteur par défaut est `none` : chaque administrateur choisit le sien. |
| D-66 | Garantie constructeur d'un bien d'occasion | Aucune n'est estimée : elle court depuis la première vente, dont on ignore la date. L'utilisateur peut saisir lui-même sa date de fin depuis la fiche (« Saisir la garantie constructeur ») ; elle est alors traitée comme une garantie constructeur à part entière. |
| D-67 | Ordre « qui appeler » | Quand plusieurs couvertures courent le même jour, la fiche les classe ainsi : garantie légale (gratuite, due par le vendeur), constructeur, extension, contrat de service, carte bancaire, autre. |
| D-68 | Liste des biens | Écran d'accueil des comptes connectés. Les biens hors service y restent, avec une étiquette : c'est justement là que la garantie sert. Les biens archivés ont leur propre liste. Les documents en cours de lecture ou à relire sont signalés en tête. |
| D-69 | Suppression d'un bien | Possible, après une page qui liste les couvertures qui disparaissent et propose plutôt l'archivage. Le document reste : il peut prouver d'autres biens. |
| D-70 | Suppression d'un document | Depuis la page du document : l'avertissement nomme les biens qui perdent leur preuve. Les biens et leurs couvertures restent ; leur fiche indique la date de suppression de la preuve. |
| D-71 | Justificatif d'une garantie manuelle | Choisi parmi les documents déjà déposés dans l'espace (pas de dépôt depuis ce formulaire). |
| D-73 | Alerte urgente ou récapitulatif | Une alerte est urgente quand elle est due et que la couverture se termine dans 7 jours au plus : elle part le jour même. Les autres attendent le récapitulatif, qui reprend les alertes prévues dans la semaine qui vient (D-29). Une personne reçoit au plus un e-mail par jour : le jour du récapitulatif, les alertes urgentes y sont incluses. |
| D-74 | Plafond hebdomadaire | Il compte les e-mails d'alerte envoyés depuis le lundi (heure de Paris), sans les échecs. Au-delà, les alertes restent en attente (D-30) : les urgentes sont retentées chaque jour, les autres au récapitulatif suivant. Une alerte dont la couverture est terminée est abandonnée. |
| D-75 | Destinataires retirés | Si tous les membres choisis pour un bien ont quitté l'espace, les alertes vont à tous les membres plutôt qu'à personne. |
| D-76 | Repousser une alerte | Depuis la fiche du bien, une fois l'alerte envoyée : une seule fois, pour 7 jours, et seulement si la couverture court encore à cette date. Le lien de l'e-mail (`/alertes/<id>/`) ouvre la fiche en basculant sur le bon espace, pour qui en est membre. |
| D-77 | Alerte du dernier jour | Si une autre couverture prend le relais, l'action est de noter le nouvel interlocuteur ; sinon, de signaler aujourd'hui tout problème à l'interlocuteur actuel. |
| D-78 | Rappels personnalisés | Par couverture : trois rappels au plus, plus l'alerte du dernier jour. Un rappel retiré est annulé, pas supprimé, pour garder l'historique de ce qui a été envoyé. |
| D-82 | Tâche quotidienne | Planifiée par l'application, à 8 h dans le fuseau de l'instance (`TZ`, Europe/Paris par défaut). Heure réglable. |
| D-84 | Suppression du compte | Depuis « Mon compte », après une page qui annonce ce qui disparaît et propose l'export, et avec le mot de passe actuel. Les espaces dont la personne est seule membre sont supprimés, et avec eux tous leurs documents, fichiers stockés compris (D-19, confirmé) ; ceux qu'elle possède avec d'autres bloquent la suppression tant qu'ils ne sont pas transférés ou supprimés (D-32) ; ceux des autres restent, sans elle. Sont aussi effacés son export, les e-mails envoyés à son adresse et les invitations qui lui étaient adressées. Dans les espaces des autres, « déposé par » et « invité par » deviennent vides. L'effacement est immédiat : pas de délai de grâce. |
| D-85 | Page de présentation | Rédigée en dernier. |
