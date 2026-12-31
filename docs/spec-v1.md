# Spécification fonctionnelle — V1

## Objet et cadrage

Ce document décrit la première version livrable. Les choix techniques sont dans [architecture.md](architecture.md) et [chiffrement.md](chiffrement.md). En cas d'écart, [decisions.md](decisions.md) prime.

### La V1 en une phrase

L'utilisateur **dépose une facture ou un ticket, l'application en extrait l'achat et la garantie, et le prévient avant que la couverture s'arrête**.

### Les trois capacités

1. Déposer un document d'achat — PDF ou photo — et en extraire automatiquement les données.
2. En déduire les garanties applicables et leurs dates de fin.
3. Alerter avant la fin de chaque couverture.

Rien d'autre. Pas de banque, pas de dépenses, pas de suggestions, pas de budget.

### Pourquoi l'alerte reste malgré la coupe

On pourrait croire que l'alerte relève déjà du « plus loin ». Elle est maintenue, et c'est une décision assumée.

Sans elle, le produit se réduit à un dossier de factures mieux rangé — ce qu'un dossier sur un disque fait déjà. L'alerte est ce qui transforme du stockage en service, et son coût de construction est faible : une date calculée et un message programmé. C'est le meilleur rapport valeur sur effort de toute la V1.

### Deux entrées, un seul traitement

Le document d'achat peut être un **PDF** ou une **photo** prise au téléphone — facture de commerce en ligne, facture papier photographiée, ticket de caisse.

Deux chemins techniques, une seule expérience : le PDF à texte natif se lit directement, tout le reste passe par la reconnaissance de caractères. L'utilisateur ne voit pas la différence.

Conséquence à assumer : la reconnaissance d'image est la brique la plus coûteuse et la plus incertaine de la V1, et c'est elle qui décide de la viabilité du produit.

### Application web seulement

La V1 est une **application web**, consultée depuis un ordinateur comme depuis un téléphone. Pas d'application mobile native, remise à plus tard.

La prise de photo passe donc par le navigateur du téléphone. C'est suffisant pour capturer une facture, au prix d'une ergonomie moins fluide qu'une application installée — limite acceptée tant que le produit cherche encore ses utilisateurs.

### Le principe d'automatisation

**L'utilisateur valide, il ne saisit pas.** L'écran de création arrive pré-rempli. Un champ vide présenté à l'utilisateur est un échec d'extraction, pas une fonctionnalité.

## Périmètre

### Ce qui entre

Tout document d'achat — PDF ou photo — que l'utilisateur décide de déposer. **Il n'y a pas de filtre d'éligibilité en V1** : c'est lui qui choisit ce qu'il veut suivre.

Le seuil de valeur et les catégories éligibles décrits précédemment n'ont plus d'objet : ils servaient à décider quelles dépenses bancaires méritaient une suggestion. Sans dépenses, la question disparaît.

En pratique l'utilisateur déposera ses gros achats, parce que ce sont eux qui portent une garantie qui compte. Le produit n'a pas besoin de le lui imposer.

### Catégories connues

Une liste de catégories sert uniquement à déduire une durée de garantie constructeur par défaut :

| Catégorie | Durée constructeur par défaut |
| --- | --- |
| Gros électroménager | 2 ans, parfois davantage selon la marque |
| Petit électroménager | 2 ans |
| Informatique et téléphonie | 1 à 2 ans |
| Image et son | 2 ans |
| Mobilier | Variable, souvent commerciale |
| Mobilité et cycles | 2 ans, pièces d'usure exclues |
| Équipement du logement | 2 ans, hors garantie installateur |
| Bricolage et jardin | 2 ans |
| Autre | Aucune, seule la garantie légale s'applique |

La catégorie est déduite de la facture et corrigeable. Quand elle est inconnue, le bien existe quand même : seule la garantie légale est calculée.

### Les travaux

Enregistrables comme n'importe quelle facture, mais leurs régimes propres — parfait achèvement, biennale, décennale — ne sont pas modélisés. L'utilisateur saisit une durée à la main s'il le souhaite.

## Parcours utilisateur

Trois parcours. Le premier est le produit.

### P1 — Déposer un document d'achat

```mermaid
flowchart TD
  A[PDF déposé] --> C{Texte natif ?}
  B[Photo prise<br/>au téléphone] --> D[Reconnaissance<br/>de caractères]
  C -->|Oui| E[Lecture directe]
  C -->|Non| D
  D --> E
  E --> F[Fiche pré-remplie]
  F --> G[L'utilisateur relit<br/>et corrige]
  G --> H[Bien créé<br/>Garanties calculées<br/>Alertes programmées]
```

Le parcours nominal ne comporte aucune saisie au clavier. L'utilisateur relit des champs pré-remplis et valide.

Une photo floue ou coupée produit des champs manquants, pas un rejet : le document est conservé et les questions portent sur ce qui manque.

### P2 — Consulter ses biens

Une fois connecté, l'utilisateur arrive directement sur **la liste de ses biens**. C'est l'écran d'accueil du produit : il montre en un coup d'œil ce qui est possédé et ce qui est encore couvert.

Depuis cette liste, une fiche par bien répond à quatre questions en un écran : suis-je couvert, par qui, jusqu'à quand, et où est le document.

Rien d'autre. Pas de recherche avancée, pas de filtres multiples, pas de vues par pièce du logement.

### P2 bis — Arriver sans être connecté

Une **page de présentation** accueille le visiteur non connecté : ce que fait le produit, à qui il s'adresse, et l'accès à l'inscription.

Elle reste sobre : une promesse, une démonstration du parcours de dépôt, un bouton. Par défaut, une instance affiche directement la page de connexion : la page de présentation s'active par configuration.

### P3 — Recevoir une alerte

Un message indiquant le bien, ce qui se termine, la date, et **la seule action à faire**. Il renvoie vers la fiche et vers la facture.

Deux issues : l'utilisateur agit, ou il repousse. Une alerte repoussée revient une fois, puis se tait.

## Modèle de données

```mermaid
erDiagram
  COMPTE ||--o{ APPARTENANCE : detient
  ESPACE ||--o{ APPARTENANCE : accorde
  ESPACE ||--o{ BIEN : possede
  BIEN ||--|| DOCUMENT : prouve_par
  BIEN ||--o{ COUVERTURE : protege_par
  COUVERTURE ||--o{ ALERTE : declenche
  BIEN }o--|| CATEGORIE : classe_dans
```

### Les entités

**Espace** — l'entité racine, le « tenant ». Un foyer, un logement, un patrimoine à suivre. Tous les biens lui appartiennent.

**Compte** — une personne qui se connecte, avec son identifiant et son adresse de notification.

**Appartenance** — le lien entre un compte et un espace. Un compte peut appartenir à plusieurs espaces ; un espace peut réunir plusieurs comptes.

**Document** — le fichier d'origine — PDF ou photo —, immuable, plus le résultat brut de l'extraction.

**Bien** — désignation, marque, modèle, catégorie, date d'achat, montant, vendeur. Numéro de série optionnel.

**Couverture** — une protection avec un début, une fin et un interlocuteur. Plusieurs par bien. C'est l'entité centrale.

**Catégorie** — porte la durée de garantie constructeur par défaut.

**Alerte** — un rappel programmé sur une couverture, avec sa date d'envoi et son état.

### Comptes et espaces

La relation est **multiple des deux côtés**. Un compte crée autant d'espaces qu'il le souhaite — résidence principale, maison de famille, logement d'un proche qu'il aide — et invite qui il veut dans chacun.

À la connexion, un compte rattaché à plusieurs espaces choisit celui qu'il consulte. Un compte qui n'en a qu'un, le cas de la grande majorité, ne voit jamais ce sélecteur.

En V1, **tous les membres d'un espace ont les mêmes droits** : voir, ajouter, modifier, supprimer. Les rôles différenciés viendront si le besoin apparaît.

Poser cette structure maintenant coûte peu. La rattraper plus tard, quand des milliers de biens sont accrochés à des comptes individuels, impose une migration douloureuse.

### Un document, un ou plusieurs biens

Une facture peut contenir plusieurs articles. L'utilisateur peut créer plusieurs biens depuis un même document ; chacun porte ses propres garanties.

Le document n'est jamais stocké en double.

## Extraction

### Entrées acceptées

| Source | Usage typique | Traitement |
| --- | --- | --- |
| PDF à texte natif | Facture d'un site marchand | Lecture directe, très fiable |
| PDF scanné | Facture numérisée | Reconnaissance de caractères |
| Photo | Facture papier, ticket de caisse | Reconnaissance de caractères |

Le PDF à texte natif reste le cas le plus fiable et le plus fréquent sur les gros achats. La photo est le cas le plus difficile, et celui qui décide de la qualité perçue du produit.

### Moteur de lecture

**Au choix de l'administrateur** : aucun, Mistral, ou toute API compatible OpenAI, y compris un modèle qui tourne chez lui. Sans moteur, le document est conservé et les champs sont saisis à la main. Voir [modules.md](modules.md).

Quand la facture part chez un prestataire, elle lui est transmise en clair : c'est dit à l'utilisateur.

Le moteur est isolé derrière une interface interne. Changer de fournisseur ne doit jamais toucher au reste de l'application.

### Qualité de prise de vue

La photo arrive cadrée n'importe comment, éclairée n'importe comment, parfois froissée. Trois parades, par ordre d'efficacité :

- **Guider à la prise de vue** — cadre affiché, détection des bords, avertissement si l'image est floue. C'est de loin le levier le plus rentable.
- **Redresser avant lecture** — correction de perspective et de contraste.
- **Demander plutôt que deviner** — un champ non lu devient une question, jamais une valeur inventée.

### Champs extraits

| Champ | Criticité | Si absent |
| --- | --- | --- |
| Date d'achat | Bloquant | Question posée à l'utilisateur |
| Désignation | Bloquant | Question posée |
| Vendeur | Élevée | Question posée |
| Montant | Moyenne | Laissé vide, sans blocage |
| Catégorie | Élevée | Déduite de la désignation, corrigeable |
| Marque | Moyenne | Laissée vide |
| Modèle ou référence | Faible | Laissé vide |
| Numéro de série | Faible | Laissé vide |

Le **vendeur** mérite une attention particulière : c'est l'interlocuteur de la garantie légale de conformité. Sans lui, l'alerte perd la moitié de son utilité.

### Confiance et correction

Chaque champ extrait porte un indice de confiance qui pilote l'affichage :

- **Haute** — affiché normalement, corrigeable sans que rien n'attire l'attention.
- **Moyenne** — mis en évidence, avec invitation à vérifier.
- **Basse ou absent** — question ciblée en langage naturel, jamais un formulaire vide.

### Le document original

Toujours conservé tel quel, jamais modifié. Accessible depuis la fiche du bien.

Règle absolue : **l'extraction est un index, le document est la preuve**. Si les deux divergent, le document a raison.

## Garanties

Trois sources de couverture : la garantie légale, la garantie constructeur déduite, et les garanties complémentaires saisies à la main. Les deux premières sont automatiques.

### Garantie légale de conformité

Calculée automatiquement, sans intervention : elle s'applique à tout bien neuf acheté auprès d'un professionnel, pour une durée de deux ans à compter de la date d'achat. L'interlocuteur est **le vendeur**, jamais le fabricant.

C'est la couverture la plus méconnue des utilisateurs et la plus facile à calculer. Elle offre donc le meilleur rapport valeur sur effort de toute la V1.

Cas particuliers à gérer : les biens d'occasion, dont la durée diffère, et les achats entre particuliers, qui n'ouvrent pas ce droit. Une question à l'enregistrement suffit.

### Garantie constructeur

Déduite de la catégorie et, quand elle est connue, de la marque. Elle est présentée comme une **estimation corrigeable**, jamais comme un fait.

Le référentiel de départ est volontairement grossier : une durée par défaut par catégorie, affinée par marque pour les cas les plus courants. Les corrections des utilisateurs alimentent son amélioration.

Piège fréquent : certaines garanties constructeur ne courent qu'après enregistrement du produit sur le site de la marque. La V1 se contente de le signaler à l'enregistrement du bien.

### Garanties complémentaires

Saisies à la main par l'utilisateur, depuis la fiche du bien : extension payante, contrat de service, garantie de carte bancaire, prolongation obtenue après enregistrement.

Champs demandés : type, date de fin ou durée, interlocuteur, et document justificatif optionnel.

### Calcul et recalcul

Les dates de fin sont **calculées, jamais figées**. Le calcul doit pouvoir être rejoué sur l'ensemble du parc si une durée par défaut est corrigée ou si une règle évolue.

Un recalcul qui déplace une date de fin doit reprogrammer les alertes associées, sans doublonner celles déjà envoyées.

### La vue « qui paie »

La fiche d'un bien affiche ses couvertures sur une frise, dans l'ordre chronologique. À tout instant, l'utilisateur voit **quelle couverture est active et qui est son interlocuteur**.

C'est la seule question qui compte le jour de la panne, et l'écran doit y répondre sans lecture.

## Alertes

### Contenu d'une alerte

Quatre éléments, pas un de plus : le bien concerné, ce qui se termine, la date, et **une seule action**.

Une alerte qui propose trois options n'est pas une alerte, c'est un menu — et elle sera ignorée.

### Événements déclencheurs

| Événement | Calendrier | Action proposée |
| --- | --- | --- |
| Fin de garantie légale | J-60, J-30, J-7 | Contacter le vendeur avant expiration |
| Fin de garantie constructeur | J-60, J-30 | Vérifier auprès du fabricant |
| Fin de garantie complémentaire | J-30 | Selon l'interlocuteur saisi |
| Bascule d'une couverture à la suivante | Le jour même | Noter le nouvel interlocuteur |

Rien d'autre ne déclenche de message. En particulier, aucune relance liée à une dépense, puisque la V1 n'en connaît aucune.

### Canal

L'e-mail, uniquement. Pas de SMS, pas de notification mobile : aucune échéance de garantie ne justifie leur coût ni leur intrusion, et le produit n'a pas d'application installée en V1.

### Sobriété

La crédibilité du produit repose entièrement sur la discipline de notification. Une application qui notifie trop est coupée, et une application coupée ne prévient plus de rien.

- Regroupement hebdomadaire par défaut ; envoi immédiat réservé aux échéances à moins de sept jours.
- Trois rappels maximum par couverture, jamais davantage.
- Une alerte repoussée revient une fois, puis se tait définitivement.
- Un plafond global de notifications par semaine, quel que soit le nombre d'événements.

### Ce qu'on ne notifie jamais

Pas de relance pour inciter à saisir des biens, pas de rappel d'inactivité, pas de message promotionnel dans le canal des alertes. Ce canal ne sert qu'aux échéances réelles, sous peine de perdre toute crédibilité.

## Règles de gestion et cas limites

| Cas | Règle V1 |
| --- | --- |
| Photo floue ou coupée | Conservée ; les champs non lus deviennent des questions |
| Ticket thermique effacé | Conservé ; saisie manuelle si rien n'est lisible |
| Document illisible ou corrompu | Refusé à l'import, message explicite |
| Achat sans document | Création manuelle d'un bien |
| Remboursement ou retour | L'utilisateur archive le bien ; les alertes s'éteignent |
| Bien revendu ou donné | Archivage avec date de sortie ; sort des listes actives, reste consultable |
| Bien tombé en panne | Marqué hors service ; historique et document subsistent |
| Même document déposé deux fois | Détection par empreinte du fichier ; proposition de fusion |
| Deux biens identiques | Autorisés sans fusion : deux téléviseurs du même modèle ont chacun leur garantie |
| Plusieurs biens sur une facture | Création de plusieurs biens depuis un document unique |
| Bien d'occasion ou entre particuliers | Garantie légale non calculée ; le bien reste enregistrable |
| Bien acheté à l'étranger | Enregistré, garantie légale non calculée automatiquement |
| Suppression d'un document | Autorisée ; les couvertures survivent, la preuve disparaît, avertissement explicite |
| Suppression du compte | Export proposé avant effacement effectif, documents compris |

### Deux règles transverses

**Rien ne se supprime en silence.** Toute suppression annonce ce qui disparaît, en particulier quand une preuve part.

**L'archivage n'est pas la suppression.** Un bien revendu ou en panne quitte les vues actives mais reste consultable : c'est ce qui permet de répondre plus tard à une question d'assurance ou de litige.

## Hors V1

Liste explicite de ce qui ne figure pas dans la première version livrable.

**Ce n'est pas une exclusion définitive, c'est un séquencement.** La V1 est un jalon de développement destiné à sortir vite un produit utilisable.

**Tout ce qui touche à l'argent — attendu rapidement après la V1**

- Connexion bancaire, import de fichiers d'export, dépenses, transactions
- Suggestions de factures manquantes, référentiel de marchands
- Budget, catégories de dépenses, enveloppes, récurrences

Le modèle de données doit laisser la place aux dépenses et à leur liaison faible aux documents.

**Autres entrées**

- Import depuis la boîte mail
- Scan de codes-barres, reconnaissance visuelle d'appareils
- Récupération des durées de garantie depuis les sites constructeurs

**Contrats et assurances**

- Contrats d'assurance comme entités, échéances, fenêtres de résiliation
- Analyse des conditions générales par IA
- Détection des doublons et de la sur-assurance

**Inventaire avancé**

- Valorisation, vétusté, valeur de remplacement à neuf
- Export d'inventaire pour déclaration de sinistre
- Suivi des démarches de sinistre
- Photos, pièces du logement, plan

**Divers**

- Droits différenciés entre les membres d'un espace
- Application mobile native
- Notifications mobiles et SMS
- Consommables, listes de courses, historique de prix
- Garanties de construction modélisées finement
