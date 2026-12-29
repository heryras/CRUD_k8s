# CRUD contacts — Angular, Go, MySQL et Kubernetes

Application de gestion des contacts (ajout, liste, modification et suppression), avec MySQL persistant dans un `StatefulSet`.

Voir [ARCHITECTURE.md](./ARCHITECTURE.md) pour le diagramme complet en couleurs et l'explication des composants.

## Prérequis

- Docker
- Node.js 22.22.3+ et npm
- Go 1.24+
- Kubernetes avec un StorageClass par défaut
- Minikube avec le contrôleur NGINX Ingress pour l’accès HTTP

## Développement local

Terminal 1 — démarrer MySQL :

```bash
docker run --name crud-mysql \
  -e MYSQL_DATABASE=contacts \
  -e MYSQL_USER=crud_user \
  -e MYSQL_PASSWORD=crud_dev_password \
  -e MYSQL_ROOT_PASSWORD=crud_root_password \
  -p 3306:3306 \
  -v "$PWD/database/init.sql:/docker-entrypoint-initdb.d/init.sql:ro" \
  -d mysql:8.4
```

Terminal 2 — démarrer l’API :

```bash
cd backend
HTTP_PORT=8081 DB_USER=crud_user DB_PASSWORD=crud_dev_password go run .
```

L’API locale écoute sur `http://localhost:8081` pour éviter les conflits avec un service déjà présent sur le port 8080. Pour MySQL Workbench, connecter `127.0.0.1:3306` avec l’utilisateur `crud_user` et le mot de passe `crud_dev_password`.

Terminal 3 — démarrer Angular :

```bash
cd frontend
npm install
npm start
```

Depuis `frontend/`, `ng serve` (ou `npm start`) lance l’application. Ouvrir <http://localhost:4200>. Le proxy Angular transmet `/api` à l’API sur le port 8081.

## Déploiement Minikube

1. Construire les images dans le moteur Docker de Minikube et les charger :

   ```bash
   eval "$(minikube docker-env)"
   docker build -t crud-frontend:latest ./frontend
   docker build -t crud-backend:latest ./backend
   ```

2. S’assurer que le contrôleur Ingress est activé, puis définir des mots de passe avant de déployer. Remplacer les valeurs `change-me-*` dans `kubernetes/secret.yaml`.

   ```bash
   minikube addons enable ingress
   kubectl apply -f kubernetes/namespace.yaml
   kubectl create configmap mysql-init \
     --from-file=init.sql=database/init.sql \
     --namespace crud-k8s \
     --dry-run=client -o yaml | kubectl apply -f -
   kubectl apply -k kubernetes/
   kubectl get pods,services,ingress,pvc -n crud-k8s
   ```

3. Récupérer l’adresse Minikube, ajouter `IP_MINIKUBE crud.local` à `/etc/hosts`, puis ouvrir <http://crud.local>.

   ```bash
   minikube ip
   ```

Le déploiement crée le ConfigMap MySQL à partir de `database/init.sql`. Les scripts présents dans `/docker-entrypoint-initdb.d` sont exécutés uniquement à la première initialisation du volume MySQL. Un ancien StatefulSet/PVC PostgreSQL reste en place pour éviter toute suppression accidentelle ; ses données ne sont pas compatibles avec MySQL et ne sont pas migrées automatiquement.

## API

| Méthode | Route | Description |
| --- | --- | --- |
| `GET` | `/api/contacts` | Lister les contacts |
| `POST` | `/api/contacts` | Créer (`name`, `email`, `phone`) |
| `PUT` | `/api/contacts/{id}` | Modifier un contact |
| `DELETE` | `/api/contacts/{id}` | Supprimer un contact |
| `GET` | `/healthz` | Vérifier l’API et MySQL |
| `GET` | `/livez` | Vérifier que l’API répond |

## Déploiement GitHub Actions

Le workflow `.github/workflows/deploy.yml` construit et publie les images sur Docker Hub, puis applique les manifests sur Minikube. Configurer les secrets GitHub `DOCKERHUB_USERNAME` et `DOCKERHUB_TOKEN`, et exécuter le runner `self-hosted` sur une machine qui a accès au cluster Minikube et à `kubectl`.
