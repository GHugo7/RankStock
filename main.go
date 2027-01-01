package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"rankstock/internal/comptes"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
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

	// * Charge le .env du dossier courant, sans ecraser les variables deja exportees
	if err := godotenv.Load(); err != nil {
		log.Printf(jaune+"Fichier .env non chargé : %v"+reset, err)
	}

	// ! DATABASE_URL doit etre definie, dans le .env ou dans le terminal (voir .env.example)
	conn, err := pgx.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf(rouge+"Connexion à la base impossible : %v"+reset, err)
	}
	defer conn.Close(ctx)
	log.Println(vert + "Connecté à la base de données" + reset)

	// * Routes du serveur web
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello World!"))
	})

	// * Nombre total de comptes
	nb, err := comptes.Compter(ctx, conn)
	if err != nil {
		log.Fatalf(rouge+"Erreur : %v"+reset, err)
	}
	log.Printf(cyan+"Comptes au total : %d"+reset, nb)

	// * Nombre de comptes disponibles
	nbDispo, err := comptes.CompterDisponibles(ctx, conn)
	if err != nil {
		log.Fatalf(rouge+"Erreur : %v"+reset, err)
	}
	log.Printf(cyan+"Comptes disponibles : %d"+reset, nbDispo)

	// * Liste des comptes
	liste, err := comptes.Lister(ctx, conn)
	if err != nil {
		log.Fatalf(rouge+"Erreur : %v"+reset, err)
	}
	for _, c := range liste {
		log.Printf("%s#%s : %s %s", c.Pseudo, c.Tag, c.Rang, c.Details)
	}

	// ! Les ports sous 1024 sont reserves a root : sur :69, le serveur ne demarre pas avec un utilisateur normal
	// TODO changer de port et verifier l'erreur renvoyee par ListenAndServe
	http.ListenAndServe(":69", r)
}
