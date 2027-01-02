// Package comptes regroupe toutes les requetes SQL sur la table comptes.
package comptes

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Compte contient les infos d'un compte a afficher.
// ! Ne pas y ajouter riot_password : il finirait dans les logs au premier affichage
type Compte struct {
	Pseudo  string
	Tag     string
	Rang    string
	Details string
}

// Compter renvoie le nombre total de comptes.
func Compter(ctx context.Context, conn *pgxpool.Pool) (int, error) {
	var nb int
	err := conn.QueryRow(ctx, "SELECT count(*) FROM comptes").Scan(&nb)
	if err != nil {
		return 0, fmt.Errorf("compter les comptes : %w", err)
	}

	return nb, nil
}

// CompterDisponibles renvoie le nombre de comptes au statut "disponible".
func CompterDisponibles(ctx context.Context, conn *pgxpool.Pool) (int, error) {
	// * $1 protege des injections SQL
	var nb int
	err := conn.QueryRow(ctx, "SELECT count(*) FROM comptes WHERE status = $1", "disponible").Scan(&nb)
	if err != nil {
		return 0, fmt.Errorf("compter les comptes disponibles : %w", err)
	}

	return nb, nil
}

// Lister renvoie tous les comptes, du plus ancien au plus recent.
func Lister(ctx context.Context, conn *pgxpool.Pool) ([]Compte, error) {
	rows, err := conn.Query(ctx, "SELECT pseudo, tag, rang, details FROM comptes ORDER BY creation_date, id")
	if err != nil {
		return nil, fmt.Errorf("lister les comptes : %w", err)
	}
	defer rows.Close()

	var liste []Compte
	for rows.Next() {
		var c Compte
		// ! Garder le meme ordre que les colonnes du SELECT
		err = rows.Scan(&c.Pseudo, &c.Tag, &c.Rang, &c.Details)
		if err != nil {
			return nil, fmt.Errorf("lire un compte : %w", err)
		}

		liste = append(liste, c)
	}

	// ! Next() renvoie aussi false en cas d'erreur, il faut donc verifier rows.Err() apres la boucle
	if rows.Err() != nil {
		return nil, fmt.Errorf("parcourir les comptes : %w", rows.Err())
	}

	return liste, nil
}
