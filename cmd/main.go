package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"cmd-history-mate/internal/repository"
	"cmd-history-mate/internal/ui"
	"cmd-history-mate/internal/usecase"
)

func main() {
	// Parse flags
	resetDB := flag.Bool("reset", false, "Veritabanını sıfırla ve seed verilerini yeniden yükle")
	flag.Parse()

	// Initialize DB
	db, err := repository.NewDB("")
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}
	defer db.Close()

	// Migrate
	if err := repository.Migrate(db); err != nil {
		log.Fatalf("Failed to migrate DB: %v", err)
	}

	ctx := context.Background()

	// Handle --reset flag
	if *resetDB {
		if err := repository.ResetDatabase(ctx, db); err != nil {
			log.Fatalf("Failed to reset DB: %v", err)
		}
		if err := repository.SeedForce(ctx, db); err != nil {
			log.Fatalf("Failed to seed DB: %v", err)
		}
		fmt.Println("Database reset and seed data reloaded.")
	} else {
		// Normal seed (only if empty)
		if err := repository.Seed(ctx, db); err != nil {
			log.Printf("Warning: Failed to seed DB: %v", err)
		}
	}

	// Initialize Repositories
	cmdRepo := repository.NewCommandRepository(db)
	catRepo := repository.NewCategoryRepository(db)
	tagRepo := repository.NewTagRepository(db)

	// Initialize Services
	cmdSvc := usecase.NewCommandService(cmdRepo)
	catSvc := usecase.NewCategoryService(catRepo)
	tagSvc := usecase.NewTagService(tagRepo)
	bmSvc := usecase.NewBookmarkService(repository.NewBookmarkRepository(db))

	// Initialize UI
	model := ui.NewModel(ctx, cmdSvc, catSvc, tagSvc, bmSvc)

	// Run TUI
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
