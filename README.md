# RankStock

Gestion d'un stock de comptes de jeu classés : les comptes, les boosters qui jouent dessus, leurs sessions et les parties jouées.

Écrit en Go, avec une base PostgreSQL.

> Projet en cours de développement. Pour l'instant, le programme se connecte à la base, compte les comptes (au total et disponibles), puis lance un serveur web avec une page qui affiche la liste des comptes et leur rang.

## Prérequis

- [Go](https://go.dev/dl/) 1.27.5 ou plus récent
- [Docker](https://docs.docker.com/get-docker/)

## Installation

1. Récupérer le projet :

   ```bash
   git clone https://github.com/GHugo7/RankStock.git
   cd RankStock
   ```

2. Créer la base de données, en choisissant un mot de passe :

   ```bash
   docker run -d --name rankstock-db \
     -e POSTGRES_PASSWORD=your_password \
     -e POSTGRES_DB=rankstock \
     -p 127.0.0.1:5432:5432 \
     postgres:17
   ```

3. Attendre quelques secondes que la base démarre, puis appliquer les migrations dans l'ordre :

   ```bash
   docker exec -i rankstock-db psql -h 127.0.0.1 -U postgres -d rankstock < migrations/001_init.sql
   docker exec -i rankstock-db psql -h 127.0.0.1 -U postgres -d rankstock < migrations/002_details_compte.sql
   ```

4. Créer le fichier `.env`, puis y remplacer `your_password` par le mot de passe choisi :

   ```bash
   cp .env.example .env
   ```

## Lancement

Depuis la racine du projet :

```bash
go run .
```

Le fichier `.env` est chargé automatiquement. Une variable déjà exportée dans le terminal garde la priorité sur celle du `.env`.

Le serveur web est ensuite accessible sur <http://localhost:6969>, et la liste des comptes sur <http://localhost:6969/comptes>. `Ctrl+C` arrête le programme.

En cas d'erreur `connection refused`, la base est probablement arrêtée :

```bash
docker start rankstock-db
```

## Configuration

| Variable | Rôle |
|---|---|
| `DATABASE_URL` | Adresse de connexion à PostgreSQL |

Le fichier `.env` contient un mot de passe : il est ignoré par Git et ne doit jamais être commité.

## Structure

```
main.go                       connexion à la base, affichage et serveur web
internal/comptes/comptes.go   requêtes SQL sur les comptes
templates/                    pages HTML
migrations/                   schéma de la base
```

## Base de données

| Table | Contenu |
|---|---|
| `users` | utilisateurs, identifiés par leur compte Discord, avec un rôle (`admin`, `booster` ou `default`) |
| `comptes` | comptes du stock, avec leur rang, leur statut et des détails libres |
| `sessions` | périodes pendant lesquelles un booster joue sur un compte |
| `parties` | parties jouées pendant une session |

Un booster ne peut avoir qu'une session ouverte à la fois, et un compte aussi.

## À venir

- Ouverture et fermeture des sessions
- Chiffrement des mots de passe des comptes
- Tests automatisés
