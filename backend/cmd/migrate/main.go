package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file if it exists
	_ = godotenv.Load()

	var migrationsPath string
	var databaseURL string

	flag.StringVar(&migrationsPath, "path", "./migrations", "Path to migrations directory")
	flag.StringVar(&databaseURL, "database", os.Getenv("DATABASE_URL"), "Database URL (or set DATABASE_URL env var)")
	flag.Parse()

	if databaseURL == "" {
		// Build database URL from individual env vars
		host := os.Getenv("DB_HOST")
		port := os.Getenv("DB_PORT")
		user := os.Getenv("DB_USER")
		password := os.Getenv("DB_PASSWORD")
		dbname := os.Getenv("DB_NAME")
		sslmode := os.Getenv("DB_SSLMODE")

		if host == "" || port == "" || user == "" || password == "" || dbname == "" {
			log.Fatal("Database connection info not provided. Set DATABASE_URL or DB_* env vars")
		}

		databaseURL = fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?sslmode=%s",
			user, password, host, port, dbname, sslmode,
		)
	}

	m, err := migrate.New(
		fmt.Sprintf("file://%s", migrationsPath),
		databaseURL,
	)
	if err != nil {
		log.Fatalf("Failed to create migrate instance: %v", err)
	}
	defer m.Close()

	if len(flag.Args()) == 0 {
		printUsage()
		os.Exit(1)
	}

	command := flag.Args()[0]

	// Handle create command separately (doesn't need database connection)
	if command == "create" {
		if len(flag.Args()) < 2 {
			log.Fatal("create command requires a migration name")
		}
		createMigration(migrationsPath, flag.Args()[1])
		return
	}

	switch command {
	case "up":
		// Apply all or N migrations up
		steps := -1 // -1 means all
		if len(flag.Args()) > 1 {
			if _, err := fmt.Sscanf(flag.Args()[1], "%d", &steps); err != nil {
				log.Fatalf("Invalid step count: %v", err)
			}
		}

		if steps == -1 {
			if err := m.Up(); err != nil && err != migrate.ErrNoChange {
				log.Fatalf("Failed to run migrations: %v", err)
			}
		} else {
			if err := m.Steps(steps); err != nil && err != migrate.ErrNoChange {
				log.Fatalf("Failed to run migrations: %v", err)
			}
		}

		version, dirty, _ := m.Version()
		fmt.Printf("Migrations applied successfully. Current version: %d (dirty: %v)\n", version, dirty)

	case "down":
		// Rollback all or N migrations down
		steps := -1 // -1 means all
		if len(flag.Args()) > 1 {
			if _, err := fmt.Sscanf(flag.Args()[1], "%d", &steps); err != nil {
				log.Fatalf("Invalid step count: %v", err)
			}
			steps = -steps // negative for down
		}

		if steps == -1 {
			if err := m.Down(); err != nil && err != migrate.ErrNoChange {
				log.Fatalf("Failed to rollback migrations: %v", err)
			}
			fmt.Println("All migrations rolled back successfully")
		} else {
			if err := m.Steps(steps); err != nil && err != migrate.ErrNoChange {
				log.Fatalf("Failed to rollback migrations: %v", err)
			}
			version, dirty, _ := m.Version()
			fmt.Printf("Rolled back successfully. Current version: %d (dirty: %v)\n", version, dirty)
		}

	case "goto":
		if len(flag.Args()) < 2 {
			log.Fatal("goto command requires a version number")
		}
		var version uint
		if _, err := fmt.Sscanf(flag.Args()[1], "%d", &version); err != nil {
			log.Fatalf("Invalid version number: %v", err)
		}
		if err := m.Migrate(version); err != nil && err != migrate.ErrNoChange {
			log.Fatalf("Failed to migrate to version %d: %v", version, err)
		}
		fmt.Printf("Migrated to version: %d\n", version)

	case "drop":
		if err := m.Drop(); err != nil {
			log.Fatalf("Failed to drop database: %v", err)
		}
		fmt.Println("Database dropped successfully")

	case "version":
		version, dirty, err := m.Version()
		if err != nil {
			log.Fatalf("Failed to get version: %v", err)
		}
		fmt.Printf("Current version: %d (dirty: %v)\n", version, dirty)

	case "force":
		if len(flag.Args()) < 2 {
			log.Fatal("force command requires a version number")
		}
		var version int
		if _, err := fmt.Sscanf(flag.Args()[1], "%d", &version); err != nil {
			log.Fatalf("Invalid version number: %v", err)
		}
		if err := m.Force(version); err != nil {
			log.Fatalf("Failed to force version: %v", err)
		}
		fmt.Printf("Forced version to: %d\n", version)

	default:
		fmt.Printf("Unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Migration tool for mini-bank-platform")
	fmt.Println("\nUsage:")
	fmt.Println("  migrate [flags] <command>")
	fmt.Println("\nCommands:")
	fmt.Println("  up                Apply all available migrations")
	fmt.Println("  down              Rollback all migrations")
	fmt.Println("  version           Show current migration version")
	fmt.Println("  force <version>   Force set migration version (use with caution)")
	fmt.Println("  drop              Drop all tables (use with caution)")
	fmt.Println("\nFlags:")
	flag.PrintDefaults()
	fmt.Println("\nEnvironment variables:")
	fmt.Println("  DATABASE_URL      Complete database URL")
	fmt.Println("  OR individual variables:")
	fmt.Println("  DB_HOST           Database host")
	fmt.Println("  DB_PORT           Database port")
	fmt.Println("  DB_USER           Database user")
	fmt.Println("  DB_PASSWORD       Database password")
	fmt.Println("  DB_NAME           Database name")
	fmt.Println("  DB_SSLMODE        SSL mode (disable, require, etc.)")
	fmt.Println("\nExamples:")
	fmt.Println("  migrate up")
	fmt.Println("  migrate down")
	fmt.Println("  migrate version")
	fmt.Println("  migrate force 3")
}
