# Architecture du projet CRUD

Diagramme coloré du parcours du code jusqu'au navigateur, avec les explications des composants plus bas.

![Diagramme coloré de l’architecture CRUD Angular, Go, MySQL et Kubernetes](./architecture.svg)

```mermaid
flowchart LR
    Dev["Développeur<br/>push sur main/master"]:::actor
    Repo["Dépôt GitHub<br/>frontend / backend / database / kubernetes"]:::source
    Build["GitHub Actions<br/>build des 2 images"]:::pipeline
    Hub["Docker Hub<br/>images taguées par commit"]:::registry
    Runner["Runner self-hosted<br/>sur la machine Minikube"]:::runner
    Browser["Navigateur<br/>http://crud.local"]:::actor

    Dev --> Repo --> Build
    Build -->|"publie frontend + backend"| Hub
    Build -->|"job de déploiement"| Runner
    Runner -->|"kubectl apply + set image"| Cluster
    Hub -.->|"téléchargement des images"| Cluster
    Browser -->|"HTTP / host crud.local"| Ingress

    subgraph Cluster["Minikube · namespace crud-k8s"]
        Ingress["Ingress NGINX<br/>crud.local"]:::ingress
        FrontSvc["Service frontend<br/>port 80"]:::app
        FrontPods["Deployment Angular + NGINX<br/>2 pods"]:::app
        ApiSvc["Service backend<br/>port 8080"]:::app
        ApiPods["Deployment API Go<br/>2 pods"]:::app
        MySQLSvc["Service headless mysql<br/>port 3306"]:::data
        MySQL["StatefulSet MySQL 8.4<br/>1 pod"]:::data
        PVC["PVC mysql-data<br/>5 GiB persistants"]:::storage
        SQL["database/init.sql"]:::config
        InitCM["ConfigMap mysql-init"]:::config
        AppConfig["ConfigMap crud-config<br/>DB_HOST / DB_PORT / DB_NAME"]:::config
        DBSecret["Secret crud-db-secret<br/>identifiants MySQL"]:::secret

        Ingress -->|"/"| FrontSvc --> FrontPods
        Ingress -->|"/api"| ApiSvc --> ApiPods
        ApiPods -->|connexion MySQL| MySQLSvc --> MySQL
        MySQL --> PVC
        SQL -->|"créé par le workflow"| InitCM -->|"monté pour l'initialisation"| MySQL
        AppConfig --> ApiPods
        AppConfig --> MySQL
        DBSecret --> ApiPods
        DBSecret --> MySQL
    end

    classDef actor fill:#fff3bf,stroke:#d69e00,color:#402f00,stroke-width:2px
    classDef source fill:#dbeafe,stroke:#2563eb,color:#172554,stroke-width:2px
    classDef pipeline fill:#ede9fe,stroke:#7c3aed,color:#3b0764,stroke-width:2px
    classDef registry fill:#e0f2fe,stroke:#0284c7,color:#082f49,stroke-width:2px
    classDef runner fill:#f3e8ff,stroke:#9333ea,color:#3b0764,stroke-width:2px
    classDef ingress fill:#ffedd5,stroke:#ea580c,color:#431407,stroke-width:2px
    classDef app fill:#dcfce7,stroke:#16a34a,color:#052e16,stroke-width:2px
    classDef data fill:#fee2e2,stroke:#dc2626,color:#450a0a,stroke-width:2px
    classDef storage fill:#fce7f3,stroke:#db2777,color:#500724,stroke-width:2px
    classDef config fill:#f1f5f9,stroke:#64748b,color:#0f172a,stroke-width:2px
    classDef secret fill:#fef9c3,stroke:#ca8a04,color:#422006,stroke-width:2px
    style Cluster fill:#f8fafc,stroke:#64748b,stroke-width:2px
```

## Comment lire le diagramme

| Composant | Rôle |
|---|---|
| Dépôt GitHub | Monorepo qui contient Angular, Go, le schéma MySQL, les manifests Kubernetes et le workflow. |
| GitHub Actions | Le job `build` construit les deux images et les publie sur Docker Hub avec un tag de commit. |
| Runner self-hosted | Le job `deploy` l'utilise pour joindre le cluster Minikube local et y appliquer les manifests. |
| Ingress NGINX | Route `/` vers le frontend et `/api` vers l'API Go sur `crud.local`. |
| Frontend | Angular est compilé dans l'image, puis NGINX sert l'application sur le port 80. |
| API Go | Gère la création, la lecture, la modification et la suppression des contacts. Elle écoute sur le port 8080 dans Kubernetes. |
| MySQL | Le `StatefulSet` maintient un pod MySQL et le Service fournit son nom DNS stable au backend. |
| PVC | Conserve les fichiers MySQL même si le pod est recréé. |
| SQL d'initialisation | Le workflow crée `mysql-init` depuis `database/init.sql`; MySQL exécute ce script à la première initialisation du volume. |
| ConfigMap et Secret | La ConfigMap contient les paramètres non sensibles; le Secret fournit les identifiants à l'API et à MySQL. |

## Ports à retenir

| Contexte | Frontend | API Go | MySQL |
|---|---:|---:|---:|
| Développement local | `localhost:4200` | `localhost:8081` | `localhost:3306` |
| Kubernetes | Ingress `/` → Service `80` | Ingress `/api` → Service `8080` | Service interne `3306` |

En local, Angular transmet `/api` au backend via [frontend/proxy.conf.json](./frontend/proxy.conf.json). Dans Kubernetes, c'est l'Ingress qui route `/api` directement au Service backend.

> **Sécurité :** ne stocke pas de vrais mots de passe dans le dépôt public. Remplace les valeurs de développement dans le Secret par une gestion sécurisée avant un déploiement réel.
