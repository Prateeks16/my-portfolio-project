package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Project struct {
	ID               int64     `json:"id"`
	Title            string    `json:"title"`
	ShortDescription string    `json:"short_description"`
	Description      string    `json:"description"`
	TechStack        string    `json:"tech_stack"`
	GithubURL        string    `json:"github_url"`
	LiveDemoURL      string    `json:"live_demo_url"`
	Image            *string   `json:"image"`
	CreatedAt        time.Time `json:"created_at"`
}

func loadProjects(ctx context.Context, pool *pgxpool.Pool) ([]Project, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, title, short_description, description, tech_stack,
		       github_url, live_demo_url, image, created_at
		FROM projects
		ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projects := []Project{}
	for rows.Next() {
		var p Project
		if err := rows.Scan(
			&p.ID,
			&p.Title,
			&p.ShortDescription,
			&p.Description,
			&p.TechStack,
			&p.GithubURL,
			&p.LiveDemoURL,
			&p.Image,
			&p.CreatedAt,
		); err != nil {
			return nil, err
		}
		p.CreatedAt = p.CreatedAt.UTC()
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

func handleProjects(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		projects, err := loadProjects(r.Context(), pool)
		if err != nil {
			log.Printf("failed to load projects: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(projects); err != nil {
			log.Printf("failed to encode projects response: %v", err)
		}
	}
}
