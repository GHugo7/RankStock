package main

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
)

func main() {
	// * Format des logs : [RankStock] date heure message
	log.SetPrefix("[RankStock] ")

	ctx := context.Background()

	// ! DATABASE_URL doit etre definie (voir .env.example), Go ne charge pas le .env tout seul
	conn, err := pgx.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("Connexion à la base impossible : %v", err)
	}
	defer conn.Close(ctx)
	log.Println("Connecté à la base de données")

	// * Nombre total de comptes
	var nb int
	err = conn.QueryRow(ctx, "SELECT count(*) FROM comptes").Scan(&nb)
	if err != nil {
		log.Fatalf("Impossible de compter les comptes : %v", err)
	}

	log.Printf("Comptes en stock : %d", nb)

	// * Nombre de comptes disponibles ($1 protege des injections SQL)
	var nbDispo int
	err = conn.QueryRow(ctx, "SELECT count(*) FROM comptes WHERE status = $1;", "disponible").Scan(&nbDispo)
	if err != nil {
		log.Fatalf("Impossible de compter les comptes disponibles : %v", err)
	}

	log.Printf("Comptes disponibles : %d", nbDispo)

	// * Liste des comptes
	rows, err := conn.Query(ctx, "SELECT pseudo, tag, rang FROM comptes ORDER BY creation_date, id;")
	if err != nil {
		log.Fatalf("Impossible de récupérer la liste des comptes : %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var pseudo string
		var tag string
		var rang string

		err = rows.Scan(&pseudo, &tag, &rang)
		if err != nil {
			log.Fatalf("Lecture d'un compte impossible : %v", err)
		}

		log.Printf("%s#%s : %s", pseudo, tag, rang)
	}

	// ! Next() renvoie aussi false en cas d'erreur, il faut donc verifier rows.Err() apres la boucle
	if rows.Err() != nil {
		log.Fatalf("Lecture de la liste interrompue : %v", rows.Err())
	}
}
