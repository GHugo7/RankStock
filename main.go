package main

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
)

// * Couleurs des logs (codes ANSI)
const (
	rouge = "\033[31m" // erreurs
	vert  = "\033[32m" // connexion reussie
	jaune = "\033[33m" // avertissements
	cyan  = "\033[36m" // infos, comptages

	// ! Toujours finir par reset, sinon la couleur deborde sur la suite du terminal
	reset = "\033[0m"
)

func main() {
	// * Format des logs : [RankStock] date heure message
	log.SetPrefix("[RankStock] ")

	ctx := context.Background()

	// ! DATABASE_URL doit etre definie (voir .env.example), Go ne charge pas le .env tout seul
	conn, err := pgx.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf(rouge+"Connexion à la base impossible : %v"+reset, err)
	}
	defer conn.Close(ctx)
	log.Println(vert + "Connecté à la base de données" + reset)

	// * Nombre total de comptes
	var nb int
	err = conn.QueryRow(ctx, "SELECT count(*) FROM comptes").Scan(&nb)
	if err != nil {
		log.Fatalf(rouge+"Impossible de compter les comptes : %v"+reset, err)
	}

	log.Printf(cyan+"Comptes au total : %d"+reset, nb)

	// * Nombre de comptes disponibles ($1 protege des injections SQL)
	var nbDispo int
	err = conn.QueryRow(ctx, "SELECT count(*) FROM comptes WHERE status = $1;", "disponible").Scan(&nbDispo)
	if err != nil {
		log.Fatalf(rouge+"Impossible de compter les comptes disponibles : %v"+reset, err)
	}

	log.Printf(cyan+"Comptes disponibles : %d"+reset, nbDispo)

	// * Liste des comptes
	rows, err := conn.Query(ctx, "SELECT pseudo, tag, rang FROM comptes ORDER BY creation_date, id;")
	if err != nil {
		log.Fatalf(rouge+"Impossible de récupérer la liste des comptes : %v"+reset, err)
	}
	defer rows.Close()

	for rows.Next() {
		var pseudo string
		var tag string
		var rang string

		err = rows.Scan(&pseudo, &tag, &rang)
		if err != nil {
			log.Fatalf(rouge+"Lecture d'un compte impossible : %v"+reset, err)
		}

		log.Printf("%s#%s : %s", pseudo, tag, rang)
	}

	// ! Next() renvoie aussi false en cas d'erreur, il faut donc verifier rows.Err() apres la boucle
	if rows.Err() != nil {
		log.Fatalf(rouge+"Lecture de la liste interrompue : %v"+reset, rows.Err())
	}
}
