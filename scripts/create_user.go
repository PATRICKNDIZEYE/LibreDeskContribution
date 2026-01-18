package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/parsers/toml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
	"github.com/lib/pq"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	var (
		firstName = flag.String("first-name", "", "First name")
		lastName  = flag.String("last-name", "", "Last name")
		email     = flag.String("email", "", "Email address")
		password  = flag.String("password", "", "Password")
		role      = flag.String("role", "Admin", "Role (Admin or Agent)")
		config    = flag.String("config", "config.toml", "Config file path")
	)
	flag.Parse()

	if *firstName == "" || *lastName == "" || *email == "" || *password == "" {
		fmt.Println("Usage: go run cmd/create_user.go -first-name='John' -last-name='Doe' -email='john@example.com' -password='Hash@12345' [-role='Admin'] [-config='config.toml']")
		os.Exit(1)
	}

	// Load config
	ko := koanf.New(".")
	if err := ko.Load(file.Provider(*config), toml.Parser()); err != nil {
		log.Fatalf("error loading config: %v", err)
	}

	// Connect to database
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s %s",
		ko.MustString("db.host"),
		ko.MustInt("db.port"),
		ko.MustString("db.user"),
		ko.MustString("db.password"),
		ko.MustString("db.database"),
		ko.String("db.ssl_mode"),
		ko.String("db.params"),
	)
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatalf("error connecting to database: %v", err)
	}
	defer db.Close()

	// Get default organization ID
	var orgID int
	err = db.Get(&orgID, "SELECT id FROM organizations WHERE slug = 'default' LIMIT 1")
	if err != nil {
		log.Fatalf("error getting default organization: %v", err)
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(*password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("error hashing password: %v", err)
	}

	// Get role ID
	var roleID int
	normalizedRole := strings.TrimSpace(*role)
	err = db.Get(&roleID, "SELECT id FROM roles WHERE name = $1 AND organization_id = $2", normalizedRole, orgID)
	if err != nil {
		if normalizedRole == "SuperAdmin" {
			var adminPerms pq.StringArray
			if err := db.Get(&adminPerms, "SELECT permissions FROM roles WHERE name = 'Admin' AND organization_id = $1", orgID); err != nil {
				log.Fatalf("error fetching Admin role permissions: %v", err)
			}
			adminPerms = append(adminPerms, "organizations:manage")
			if err := db.Get(&roleID, `
				INSERT INTO roles (organization_id, permissions, "name", description)
				VALUES ($1, $2, 'SuperAdmin', 'Global administrator for managing organizations.')
				RETURNING id
			`, orgID, pq.Array(adminPerms)); err != nil {
				log.Fatalf("error creating SuperAdmin role: %v", err)
			}
		} else {
			log.Fatalf("error getting role '%s': %v", normalizedRole, err)
		}
	}

	// Insert user with role
	var userID int
	err = db.QueryRow(`
		WITH inserted_user AS (
			INSERT INTO users (organization_id, email, type, first_name, last_name, "password", avatar_url)
			VALUES ($1, $2, 'agent', $3, $4, $5, $6)
			RETURNING id AS user_id, organization_id
		)
		INSERT INTO user_roles (user_id, role_id)
		SELECT iu.user_id, $7
		FROM inserted_user iu
		RETURNING user_id
	`, orgID, *email, *firstName, *lastName, hashedPassword, "", roleID).Scan(&userID)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			var existingID int
			var existingOrgID int
			if err := db.Get(&existingID, "SELECT id FROM users WHERE email = $1 AND deleted_at IS NULL LIMIT 1", *email); err != nil {
				log.Fatalf("error fetching existing user: %v", err)
			}
			if err := db.Get(&existingOrgID, "SELECT organization_id FROM users WHERE id = $1", existingID); err != nil {
				log.Fatalf("error fetching existing user org: %v", err)
			}
			if _, err := db.Exec(`UPDATE users SET "password" = $1 WHERE id = $2`, hashedPassword, existingID); err != nil {
				log.Fatalf("error updating password: %v", err)
			}
			if _, err := db.Exec(`DELETE FROM user_roles WHERE user_id = $1`, existingID); err != nil {
				log.Fatalf("error clearing existing roles: %v", err)
			}
			if _, err := db.Exec(`INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)`, existingID, roleID); err != nil {
				log.Fatalf("error assigning role: %v", err)
			}
			fmt.Printf("✅ User updated successfully!\n")
			fmt.Printf("   ID: %d\n", existingID)
			fmt.Printf("   Email: %s\n", *email)
			fmt.Printf("   Password: %s\n", *password)
			fmt.Printf("   Role: %s\n", normalizedRole)
			fmt.Printf("   Organization ID: %d\n", existingOrgID)
			return
		}
		log.Fatalf("error creating user: %v", err)
	}

	fmt.Printf("✅ User created successfully!\n")
	fmt.Printf("   ID: %d\n", userID)
	fmt.Printf("   Name: %s %s\n", *firstName, *lastName)
	fmt.Printf("   Email: %s\n", *email)
	fmt.Printf("   Password: %s\n", *password)
	fmt.Printf("   Role: %s\n", normalizedRole)
	fmt.Printf("   Organization ID: %d\n", orgID)
}
