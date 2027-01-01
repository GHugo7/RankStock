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

	conn, err := pgx.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("Connexion impossible : ", err)
	}
	defer conn.Close(ctx)

	var nb int64
	err = conn.QueryRow(ctx, "SELECT count(*) FROM comptes").Scan(&nb)
	if err != nil {
		log.Fatal("Requete ratee : ", err)
	}

	fmt.Println("Nombre de comptes ", nb)
}
