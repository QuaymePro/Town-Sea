package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/argon2"
)

func main() {
	// Parse flags
	seedProperties := flag.Bool("properties", true, "Seed sample properties")
	seedSearches := flag.Bool("searches", true, "Seed sample saved searches")
	force := flag.Bool("force", false, "Force seed even if data exists")
	flag.Parse()

	// Local convenience: load .env from the repo root (same pattern as
	// cmd/server/main.go). Missing file is normal in production (real env
	// vars) — INFO and continue. Unparseable file warns and continues.
	if err := godotenv.Load(); err != nil {
		if os.IsNotExist(err) {
			log.Println("INFO no .env file found, relying on OS environment variables")
		} else {
			log.Printf("WARN could not parse .env file, relying on OS environment variables: %v", err)
		}
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	ctx := context.Background()

	// Test connection
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}

	log.Println("✅ Connected to database")

	// Seed admin
	if err := seedAdmin(ctx, db, *force); err != nil {
		log.Fatalf("Failed to seed admin: %v", err)
	}

	// Seed sample properties
	if *seedProperties {
		if err := seedPropertiesFunc(ctx, db, *force); err != nil {
			log.Fatalf("Failed to seed properties: %v", err)
		}
	}

	// Seed sample saved searches
	if *seedSearches {
		if err := seedSavedSearches(ctx, db, *force); err != nil {
			log.Fatalf("Failed to seed saved searches: %v", err)
		}
	}

	log.Println("✅ Seeding complete!")
}

func seedAdmin(ctx context.Context, db *sql.DB, force bool) error {
	// Idempotency is scoped to the seed's OWN account (email-specific): other
	// admins in the table must never suppress creating admin@townsea.com.
	var count int
	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE email = 'admin@townsea.com'").Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check admin existence: %w", err)
	}

	if count > 0 && !force {
		log.Println("ℹ️  admin@townsea.com already exists (use -force to recreate it)")
		return nil
	}

	if count > 0 && force {
		// Delete only the seed's own admin account — never other admins.
		_, err := db.ExecContext(ctx, "DELETE FROM users WHERE email = 'admin@townsea.com'")
		if err != nil {
			return fmt.Errorf("failed to delete existing admin: %w", err)
		}
		log.Println("🗑️  Removed existing admin@townsea.com")
	}

	// Generate password hash for "townandseaAD"
	password := "townandseaAD"
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return fmt.Errorf("failed to generate salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		1,       // time
		64*1024, // memory (64MB)
		4,       // threads
		32,      // key length
	)

	hashString := fmt.Sprintf("$argon2id$v=19$m=65536,t=1,p=4$%s$%s",
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	)

	// Insert admin user
	_, err = db.ExecContext(ctx, `
		INSERT INTO users (id, email, name, password_hash, role, created_at, updated_at)
		VALUES (
			gen_random_uuid(),
			'admin@townsea.com',
			'TownSea Admin',
			$1,
			'admin',
			NOW(),
			NOW()
		)
	`, hashString)
	if err != nil {
		return fmt.Errorf("failed to insert admin: %w", err)
	}

	log.Println("✅ Admin user created: admin@townsea.com / townandseaAD")
	return nil
}

func seedPropertiesFunc(ctx context.Context, db *sql.DB, force bool) error {
	// Get admin user ID
	var adminID string
	err := db.QueryRowContext(ctx, "SELECT id FROM users WHERE role = 'admin' LIMIT 1").Scan(&adminID)
	if err != nil {
		return fmt.Errorf("failed to get admin ID: %w", err)
	}

	// Check if properties already exist
	var count int
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM properties").Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check properties: %w", err)
	}

	if count > 0 && !force {
		log.Printf("ℹ️  %d properties already exist (use -force to override)\n", count)
		return nil
	}

	if count > 0 && force {
		_, err := db.ExecContext(ctx, "DELETE FROM properties")
		if err != nil {
			return fmt.Errorf("failed to delete existing properties: %w", err)
		}
		log.Println("🗑️  Removed existing properties")
	}

	// Sample properties
	properties := []struct {
		title        string
		description  string
		price        int64
		currency     string
		listingType  string
		status       string
		propertyType string
		bedrooms     int
		bathrooms    int
		areaValue    int64
		address      string
		city         string
		region       string
		country      string
		postalCode   string
		latitude     float64
		longitude    float64
		features     string
	}{
		{
			title:        "Luxury Beachfront Villa",
			description:  "Stunning 4-bedroom beachfront villa with panoramic ocean views. Private pool, direct beach access, and modern finishes throughout.",
			price:        350000000,
			currency:     "NGN",
			listingType:  "sale",
			status:       "published",
			propertyType: "house",
			bedrooms:     4,
			bathrooms:    3,
			areaValue:    450,
			address:      "1 Ocean Drive",
			city:         "Lagos",
			region:       "Lagos",
			country:      "Nigeria",
			postalCode:   "100001",
			latitude:     6.4281,
			longitude:    3.4219,
			features:     `{"has_pool": true, "has_garden": true, "has_garage": true, "has_sea_view": true, "year_built": 2020}`,
		},
		{
			title:        "Modern Apartment in VI",
			description:  "Contemporary 2-bedroom apartment in the heart of Victoria Island. Close to restaurants, shops, and the business district.",
			price:        185000000,
			currency:     "NGN",
			listingType:  "sale",
			status:       "published",
			propertyType: "apartment",
			bedrooms:     2,
			bathrooms:    2,
			areaValue:    120,
			address:      "45 Ahmadu Bello Way",
			city:         "Lagos",
			region:       "Lagos",
			country:      "Nigeria",
			postalCode:   "100001",
			latitude:     6.4315,
			longitude:    3.4132,
			features:     `{"has_pool": false, "has_gym": true, "has_security": true, "has_parking": true, "year_built": 2018}`,
		},
		{
			title:        "Spacious Family Home in Surulere",
			description:  "Well-maintained 3-bedroom home in a quiet Surulere neighborhood. Large living area, garden, and secure parking.",
			price:        95000000,
			currency:     "NGN",
			listingType:  "sale",
			status:       "published",
			propertyType: "house",
			bedrooms:     3,
			bathrooms:    2,
			areaValue:    200,
			address:      "12 Bode Thomas Street",
			city:         "Lagos",
			region:       "Lagos",
			country:      "Nigeria",
			postalCode:   "100001",
			latitude:     6.4925,
			longitude:    3.3195,
			features:     `{"has_garden": true, "has_garage": true, "has_security": true, "year_built": 2010}`,
		},
		{
			title:        "Luxury Rentals in Ikoyi",
			description:  "Premium 3-bedroom apartment with panoramic city views. High-end finishes, 24/7 security, and all amenities.",
			price:        8000000,
			currency:     "NGN",
			listingType:  "rent",
			status:       "published",
			propertyType: "apartment",
			bedrooms:     3,
			bathrooms:    3,
			areaValue:    180,
			address:      "8 Awolowo Road",
			city:         "Lagos",
			region:       "Lagos",
			country:      "Nigeria",
			postalCode:   "100001",
			latitude:     6.4548,
			longitude:    3.4132,
			features:     `{"has_pool": true, "has_gym": true, "has_security": true, "has_parking": true, "has_city_view": true, "year_built": 2022}`,
		},
		{
			title:        "Cozy Studio in Yaba",
			description:  "Affordable studio apartment close to UNILAG and Yaba tech hub. Perfect for students and young professionals.",
			price:        650000,
			currency:     "NGN",
			listingType:  "rent",
			status:       "published",
			propertyType: "apartment",
			bedrooms:     1,
			bathrooms:    1,
			areaValue:    45,
			address:      "22 Herbert Macaulay Road",
			city:         "Lagos",
			region:       "Lagos",
			country:      "Nigeria",
			postalCode:   "100001",
			latitude:     6.4984,
			longitude:    3.3644,
			features:     `{"has_security": true, "year_built": 2015}`,
		},
		{
			title:        "Lekki Phase 1 Family Home",
			description:  "Spacious 5-bedroom home in Lekki Phase 1 with large garden and swimming pool. Quiet street, near schools and supermarkets.",
			price:        450000000,
			currency:     "NGN",
			listingType:  "sale",
			status:       "published",
			propertyType: "house",
			bedrooms:     5,
			bathrooms:    4,
			areaValue:    550,
			address:      "3 Admiralty Way",
			city:         "Lagos",
			region:       "Lagos",
			country:      "Nigeria",
			postalCode:   "100001",
			latitude:     6.4398,
			longitude:    3.4438,
			features:     `{"has_pool": true, "has_garden": true, "has_garage": true, "has_security": true, "year_built": 2019}`,
		},
		{
			title:        "Affordable Rental in Oshodi",
			description:  "Compact 2-bedroom apartment with good transport links. Great value for money in a central location.",
			price:        400000,
			currency:     "NGN",
			listingType:  "rent",
			status:       "published",
			propertyType: "apartment",
			bedrooms:     2,
			bathrooms:    1,
			areaValue:    70,
			address:      "15 Oshodi Road",
			city:         "Lagos",
			region:       "Lagos",
			country:      "Nigeria",
			postalCode:   "100001",
			latitude:     6.5502,
			longitude:    3.3126,
			features:     `{"has_security": true, "year_built": 2008}`,
		},
		{
			title:        "Elegant Apartment in GRA Ikeja",
			description:  "Well-appointed 3-bedroom apartment in the prestigious GRA Ikeja neighborhood. Close to airports, malls, and top schools.",
			price:        250000000,
			currency:     "NGN",
			listingType:  "sale",
			status:       "published",
			propertyType: "apartment",
			bedrooms:     3,
			bathrooms:    3,
			areaValue:    160,
			address:      "10 Oluwole Close",
			city:         "Lagos",
			region:       "Lagos",
			country:      "Nigeria",
			postalCode:   "100001",
			latitude:     6.6021,
			longitude:    3.3620,
			features:     `{"has_pool": true, "has_gym": true, "has_security": true, "has_parking": true, "year_built": 2021}`,
		},
	}

	for _, p := range properties {
		// Generate location geography from lat/lng
		location := fmt.Sprintf("POINT(%f %f)", p.longitude, p.latitude)

		_, err := db.ExecContext(ctx, `
			INSERT INTO properties (
				id, agent_id, title, description, price_amount, price_currency,
				listing_type, status, property_type, bedrooms, bathrooms, area_value, area_unit,
				address_line, city, region, country, postal_code,
				latitude, longitude, location, features, created_at, updated_at
			)
			VALUES (
				gen_random_uuid(),
				$1, $2, $3, $4, $5,
				$6, $7, $8, $9, $10, $11, $12,
				$13, $14, $15, $16, $17,
				$18, $19, ST_GeomFromText($20, 4326), $21,
				NOW(), NOW()
			)
		`,
			adminID,
			p.title,
			p.description,
			p.price,
			p.currency,
			p.listingType,
			p.status,
			p.propertyType,
			p.bedrooms,
			p.bathrooms,
			p.areaValue,
			"sqm",
			p.address,
			p.city,
			p.region,
			p.country,
			p.postalCode,
			p.latitude,
			p.longitude,
			location,
			p.features,
		)
		if err != nil {
			return fmt.Errorf("failed to insert property '%s': %w", p.title, err)
		}
	}

	log.Printf("✅ Seeded %d sample properties\n", len(properties))
	return nil
}

func seedSavedSearches(ctx context.Context, db *sql.DB, force bool) error {
	// Idempotency is scoped to the seed's OWN client account: reuse
	// client@townsea.com when present, create it otherwise. Other clients
	// in the table never satisfy this check.
	var userID string
	err := db.QueryRowContext(ctx, "SELECT id FROM users WHERE email = 'client@townsea.com' LIMIT 1").Scan(&userID)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("failed to look up seed client: %w", err)
	}
	if err == sql.ErrNoRows {
		// No seed client exists, create one
		log.Println("ℹ️  No client user found, creating one...")

		salt := make([]byte, 16)
		if _, err := rand.Read(salt); err != nil {
			return fmt.Errorf("failed to generate salt: %w", err)
		}

		hash := argon2.IDKey(
			[]byte("client123"),
			salt,
			1,
			64*1024,
			4,
			32,
		)

		hashString := fmt.Sprintf("$argon2id$v=19$m=65536,t=1,p=4$%s$%s",
			base64.RawStdEncoding.EncodeToString(salt),
			base64.RawStdEncoding.EncodeToString(hash),
		)

		err = db.QueryRowContext(ctx, `
			INSERT INTO users (id, email, password_hash, role, name, created_at, updated_at)
			VALUES (gen_random_uuid(), $1, $2, 'client', 'Test Client', NOW(), NOW())
			RETURNING id
		`, "client@townsea.com", hashString).Scan(&userID)
		if err != nil {
			return fmt.Errorf("failed to create client user: %w", err)
		}
		log.Println("✅ Created client user: client@townsea.com / client123")
	}

	// Check if saved searches exist
	var count int
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM saved_searches WHERE user_id = $1", userID).Scan(&count)
	if err != nil {
		// Table might not exist yet, skip
		log.Println("ℹ️  Saved searches table not ready, skipping seed (run migrations first)")
		return nil
	}

	if count > 0 && !force {
		log.Printf("ℹ️  %d saved searches already exist for client (use -force to override)\n", count)
		return nil
	}

	if count > 0 && force {
		_, err := db.ExecContext(ctx, "DELETE FROM saved_searches WHERE user_id = $1", userID)
		if err != nil {
			return fmt.Errorf("failed to delete existing saved searches: %w", err)
		}
		log.Println("🗑️  Removed existing saved searches")
	}

	savedSearches := []struct {
		name    string
		filters string
	}{
		{
			name: "2-Bed Apartments in Lagos Under ₦200M",
			filters: `{
				"min_price": 100000000,
				"max_price": 200000000,
				"listing_type": "sale",
				"property_type": "apartment",
				"bedrooms": 2,
				"city": "Lagos"
			}`,
		},
		{
			name: "Affordable Rentals in Surulere",
			filters: `{
				"max_price": 500000,
				"listing_type": "rent",
				"city": "Lagos",
				"q": "Surulere"
			}`,
		},
		{
			name: "Luxury Rentals with Pool",
			filters: `{
				"listing_type": "rent",
				"q": "pool",
				"min_price": 5000000
			}`,
		},
		{
			name: "Beachfront Houses in Lagos",
			filters: `{
				"property_type": "house",
				"listing_type": "sale",
				"q": "beach"
			}`,
		},
	}

	for _, ss := range savedSearches {
		_, err := db.ExecContext(ctx, `
			INSERT INTO saved_searches (id, user_id, name, filters, is_active, created_at, updated_at)
			VALUES (gen_random_uuid(), $1, $2, $3::jsonb, true, NOW(), NOW())
		`, userID, ss.name, ss.filters)
		if err != nil {
			return fmt.Errorf("failed to insert saved search '%s': %w", ss.name, err)
		}
	}

	log.Printf("✅ Seeded %d sample saved searches for client\n", len(savedSearches))
	return nil
}
