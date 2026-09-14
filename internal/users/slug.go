// Package users provides user-related utilities (Stage-12A).
package users

import (
	"database/sql"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// reservedWords are slugs that conflict with application routes.
var reservedWords = map[string]bool{
	"admin":      true,
	"agents":     true,
	"api":        true,
	"dashboard":  true,
	"login":      true,
	"properties": true,
	"register":   true,
	"leads":      true,
	"search":     true,
	"system":     true,
	"users":      true,
	"contact":    true,
	"about":      true,
	"help":       true,
	"privacy":    true,
	"terms":      true,
	"settings":   true,
	"profile":    true,
}

var nonAlphanum = regexp.MustCompile(`[^a-z0-9]+`)
var leadingTrailingHyphens = regexp.MustCompile(`^-|-$`)

// GenerateSlug creates a URL-safe slug from a name.
// Rules: lowercase, apostrophes stripped, non-alphanumerics → hyphens,
// leading/trailing hyphens removed.
func GenerateSlug(name string) string {
	slug := strings.ToLower(strings.TrimSpace(name))
	slug = strings.ReplaceAll(slug, "'", "")
	slug = nonAlphanum.ReplaceAllString(slug, "-")
	slug = leadingTrailingHyphens.ReplaceAllString(slug, "")
	if slug == "" {
		slug = "user"
	}
	return slug
}

// SlugExistsFunc is a callback to check if a slug is already taken.
// Returns true if the slug exists in the database.
type SlugExistsFunc func(slug string) (bool, error)

// ResolveSlug generates a unique slug, handling collisions and reserved words.
// If the base slug is reserved or already taken, it appends -2, -3, etc.
// If all numbered variants are taken, it appends a short UUID suffix.
func ResolveSlug(name string, exists SlugExistsFunc) (string, error) {
	base := GenerateSlug(name)

	// Check reserved words
	if reservedWords[base] {
		return resolveWithSuffix(base, exists)
	}

	// Check if base is available
	taken, err := exists(base)
	if err != nil {
		return "", err
	}
	if !taken {
		return base, nil
	}

	return resolveWithSuffix(base, exists)
}

func resolveWithSuffix(base string, exists SlugExistsFunc) (string, error) {
	// Try numbered variants: base-2, base-3, ... base-10
	for i := 2; i <= 10; i++ {
		candidate := base + "-" + strconv.Itoa(i)
		taken, err := exists(candidate)
		if err != nil {
			return "", err
		}
		if !taken {
			return candidate, nil
		}
	}

	// All numbered variants taken — use short UUID suffix
	id, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	shortID := id.String()[:8] // first 8 chars of UUID
	candidate := base + "-" + shortID

	// This should never collide, but check anyway
	taken, err := exists(candidate)
	if err != nil {
		return "", err
	}
	if taken {
		// Extremely unlikely — append full UUID
		candidate = base + "-" + id.String()
	}

	return candidate, nil
}

// IsReservedSlug returns true if the slug conflicts with application routes.
func IsReservedSlug(slug string) bool {
	return reservedWords[slug]
}

// NullSlugFromName generates a sql.NullString slug for database storage.
// Returns NullString{String: slug, Valid: true}.
func NullSlugFromName(name string) sql.NullString {
	slug := GenerateSlug(name)
	return sql.NullString{String: slug, Valid: true}
}

// ValidateSlug checks if a slug is valid for use.
// Rules: lowercase, alphanumeric + hyphens, 3-64 chars, not a reserved word.
func ValidateSlug(slug string) error {
	if len(slug) < 3 {
		return fmt.Errorf("slug must be at least 3 characters")
	}
	if len(slug) > 64 {
		return fmt.Errorf("slug must be at most 64 characters")
	}
	if !regexp.MustCompile(`^[a-z0-9-]+$`).MatchString(slug) {
		return fmt.Errorf("slug must contain only lowercase letters, numbers, and hyphens")
	}
	if reservedWords[slug] {
		return fmt.Errorf("slug %q is reserved", slug)
	}
	return nil
}
