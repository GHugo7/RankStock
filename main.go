package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()

	// ! DATABASE_URL doit etre definie (voir .env.example), Go ne charge pas le .env tout seul
	conn, err := pgx.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("Connexion impossible : ", err)
	}
	defer conn.Close(ctx)

	// * Nombre total de comptes
	var nb int64
	err = conn.QueryRow(ctx, "SELECT count(*) FROM comptes").Scan(&nb)
	if err != nil {
		log.Fatal("Requete ratee : ", err)
	}

	fmt.Println("Nombre de comptes ", nb)

	// * Nombre de comptes disponibles ($1 protege des injections SQL)
	var nbDispo int
	err = conn.QueryRow(ctx, "SELECT count(*) FROM comptes WHERE status = $1;", "disponible").Scan(&nbDispo)
	if err != nil {
		log.Fatal("Requete ratee : ", err)
	}

	fmt.Println("Nombre de comptes disponible : ", nbDispo)

	// * Liste des comptes
	rows, err := conn.Query(ctx, "SELECT pseudo, tag, rang FROM comptes ORDER BY pseudo;")
	if err != nil {
		log.Fatal("Requete ratee : ", err)
	}
	defer rows.Close()

	for rows.Next() {
		var pseudo string
		var tag string
		var rang string

		err = rows.Scan(&pseudo, &tag, &rang)
		if err != nil {
			log.Fatal("Erreur lors du scan : ", err)
		}

		fmt.Printf("%s#%s : %s\n", pseudo, tag, rang)
	}

	// ! Next() renvoie aussi false en cas d'erreur, il faut donc verifier rows.Err() apres la boucle
	if rows.Err() != nil {
		log.Fatalf("Erreur rows: %v", rows.Err())
		return
	}
}
