package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"rankstock/internal/comptes"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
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
	conn, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf(rouge+"DATABASE_URL invalide : %v"+reset, err)
	}
	defer conn.Close()

	// ! pgxpool.New ne verifie pas que la base repond, c'est Ping qui le fait
	if err = conn.Ping(ctx); err != nil {
		log.Fatalf(rouge+"Connexion à la base impossible : %v"+reset, err)
	}
	log.Println(vert + "Connecté à la base de données" + reset)

	// * Routes du serveur web
	router := chi.NewRouter()
	router.Use(middleware.Logger)
	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello World!"))
	})

	// * Page /comptes : liste des comptes en texte brut
	router.Get("/comptes", func(w http.ResponseWriter, r *http.Request) {
		liste, err := comptes.Lister(r.Context(), conn)
		if err != nil {
			// ! Le detail de l'erreur reste dans les logs, ne pas l'envoyer au visiteur
			log.Printf(rouge+"Erreur : %v"+reset, err)
			http.Error(w, "Impossible d'afficher les comptes", 500)
			return
		}
		for _, c := range liste {
			fmt.Fprintf(w, "%s#%s : %s %s\n", c.Pseudo, c.Tag, c.Rang, c.Details)
		}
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

	// * Serveur web : le programme reste bloque ici jusqu'a Ctrl+C
	log.Println(cyan + "Démarrage du serveur web sur http://localhost:6969" + reset)
	if err := http.ListenAndServe(":6969", router); err != nil {
		log.Fatalf(rouge+"Serveur web arrêté : %v"+reset, err)
	}
}
