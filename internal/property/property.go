package property

import (
	"database/sql"
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/townandsea/townandsea/internal/db"
)

// Valid enum sets (mirror the CHECK constraints in 000003_properties.up.sql).
var (
	validListingTypes = map[string]bool{"sale": true, "rent": true}
	validStatuses     = map[string]bool{"draft": true, "published": true, "archived": true}
	validPropTypes    = map[string]bool{
		"apartment": true, "house": true, "villa": true,
		"penthouse": true, "land": true, "commercial": true,
	}
	validAreaUnits = map[string]bool{"sqm": true, "sqft": true}
)

// createRequest is the JSON body for POST /properties and PUT /properties/:id.
// agent_id is deliberately absent: identity always comes from the session.
type createRequest struct {
	Title         string          `json:"title"`
	Description   string          `json:"description"`
	ListingType   string          `json:"listing_type"`
	Status        string          `json:"status"`
	PropertyType  string          `json:"property_type"`
	PriceAmount   float64         `json:"price_amount"`
	PriceCurrency string          `json:"price_currency"`
	Bedrooms      *int32          `json:"bedrooms"`
	Bathrooms     *int32          `json:"bathrooms"`
	AreaValue     *float64        `json:"area_value"`
	AreaUnit      *string         `json:"area_unit"`
	AddressLine   string          `json:"address_line"`
	City          string          `json:"city"`
	Region        string          `json:"region"`
	Country       string          `json:"country"`
	PostalCode    string          `json:"postal_code"`
	Latitude      *float64        `json:"latitude"`
	Longitude     *float64        `json:"longitude"`
	Features      json.RawMessage `json:"features"`
}

// displayPrice is the read-time converted price. Canonical price_amount /
// price_currency are always present alongside it; conversion never writes back.
type displayPrice struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

type propertyResponse struct {
	ID            string       `json:"id"`
	AgentID       string       `json:"agent_id"`
	Title         string       `json:"title"`
	Description   string       `json:"description"`
	ListingType   string       `json:"listing_type"`
	Status        string       `json:"status"`
	PropertyType  string       `json:"property_type"`
	PriceAmount   string       `json:"price_amount"`
	PriceCurrency string       `json:"price_currency"`
	DisplayPrice  displayPrice `json:"display_price"`
	Bedrooms      *int32       `json:"bedrooms,omitempty"`
	Bathrooms     *int32       `json:"bathrooms,omitempty"`
	AreaValue     *string      `json:"area_value,omitempty"`
	AreaUnit      *string      `json:"area_unit,omitempty"`
	AddressLine   string       `json:"address_line"`
	City          string       `json:"city"`
	Region        string       `json:"region"`
	Country       string       `json:"country"`
	PostalCode    string       `json:"postal_code"`
	Latitude      *float64     `json:"latitude,omitempty"`
	Longitude     *float64     `json:"longitude,omitempty"`
	// Stage-05: set only by radius search, in meters.
	DistanceMeters *float64 `json:"distance_meters,omitempty"`
	// Stage-12C: admin-curated landing feature flag (additive field).
	Featured bool `json:"featured"`
	// Stage-06: cover thumbnail URL (position 0), attached by list/search
	// endpoints. Absent when the property has no photos.
	CoverThumbnailURL *string         `json:"cover_thumbnail_url,omitempty"`
	Features          json.RawMessage `json:"features"`
	CreatedAt         string          `json:"created_at"`
	UpdatedAt         string          `json:"updated_at"`
	// createdAtTime mirrors CreatedAt for server-side date filtering
	// (matches-since logic). Unexported: never serialized.
	createdAtTime time.Time
}

// validateCreate checks required fields and enum values.
// Returns the normalized status (default "draft") or an error message.
func validateCreate(req *createRequest) (string, string) {
	req.Title = strings.TrimSpace(req.Title)
	req.ListingType = strings.ToLower(strings.TrimSpace(req.ListingType))
	req.PropertyType = strings.ToLower(strings.TrimSpace(req.PropertyType))
	req.PriceCurrency = strings.ToUpper(strings.TrimSpace(req.PriceCurrency))
	req.AddressLine = strings.TrimSpace(req.AddressLine)
	req.City = strings.TrimSpace(req.City)
	req.Country = strings.TrimSpace(req.Country)
	req.Status = strings.ToLower(strings.TrimSpace(req.Status))

	if req.Title == "" {
		return "", "title is required"
	}
	if !validListingTypes[req.ListingType] {
		return "", "listing_type must be one of: sale, rent"
	}
	if !validPropTypes[req.PropertyType] {
		return "", "property_type must be one of: apartment, house, villa, penthouse, land, commercial"
	}
	if req.PriceAmount <= 0 {
		return "", "price_amount must be greater than 0"
	}
	if len(req.PriceCurrency) != 3 {
		return "", "price_currency must be a 3-letter ISO 4217 code"
	}
	if req.AddressLine == "" {
		return "", "address_line is required"
	}
	if req.City == "" {
		return "", "city is required"
	}
	if req.Country == "" {
		return "", "country is required"
	}
	status := req.Status
	if status == "" {
		status = "draft"
	}
	if !validStatuses[status] {
		return "", "status must be one of: draft, published, archived"
	}
	if req.Bedrooms != nil && *req.Bedrooms < 0 {
		return "", "bedrooms must be >= 0"
	}
	if req.Bathrooms != nil && *req.Bathrooms < 0 {
		return "", "bathrooms must be >= 0"
	}
	if req.AreaValue != nil && *req.AreaValue <= 0 {
		return "", "area_value must be greater than 0"
	}
	if req.AreaUnit != nil {
		u := strings.ToLower(strings.TrimSpace(*req.AreaUnit))
		if !validAreaUnits[u] {
			return "", "area_unit must be one of: sqm, sqft"
		}
		*req.AreaUnit = u
	}
	if req.Latitude != nil && (*req.Latitude < -90 || *req.Latitude > 90) {
		return "", "latitude must be between -90 and 90"
	}
	if req.Longitude != nil && (*req.Longitude < -180 || *req.Longitude > 180) {
		return "", "longitude must be between -180 and 180"
	}
	if len(req.Features) > 0 && !json.Valid(req.Features) {
		return "", "features must be valid JSON"
	}
	return status, ""
}

func nullInt32(v *int32) sql.NullInt32 {
	if v == nil {
		return sql.NullInt32{}
	}
	return sql.NullInt32{Int32: *v, Valid: true}
}

func nullFloat64(v *float64) sql.NullFloat64 {
	if v == nil {
		return sql.NullFloat64{}
	}
	return sql.NullFloat64{Float64: *v, Valid: true}
}

func nullStringFromFloat(v *float64) sql.NullString {
	if v == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: strconv.FormatFloat(*v, 'f', -1, 64), Valid: true}
}

func nullStringFromStr(v *string) sql.NullString {
	if v == nil || strings.TrimSpace(*v) == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: *v, Valid: true}
}

// toResponse maps a db.Property to its API shape, computing display_price.
// requested is the ?currency= value (already upper-cased, may be empty).
// convert is a function returning (convertedAmount, ok) for base->target.
func toResponse(p db.Property, requested string, convert func(base, target, amountStr string) (float64, bool)) propertyResponse {
	amount, _ := strconv.ParseFloat(p.PriceAmount, 64)
	dp := displayPrice{Amount: amount, Currency: p.PriceCurrency}
	if requested != "" && requested != p.PriceCurrency {
		if v, ok := convert(p.PriceCurrency, requested, p.PriceAmount); ok {
			dp = displayPrice{Amount: v, Currency: requested}
		}
	}
	features := p.Features
	if len(features) == 0 {
		features = json.RawMessage("{}")
	}
	resp := propertyResponse{
		ID: p.ID.String(), AgentID: p.AgentID.String(),
		Title: p.Title, Description: p.Description,
		ListingType: p.ListingType, Status: p.Status, PropertyType: p.PropertyType,
		PriceAmount: p.PriceAmount, PriceCurrency: p.PriceCurrency, DisplayPrice: dp,
		AddressLine: p.AddressLine, City: p.City, Region: p.Region,
		Country: p.Country, PostalCode: p.PostalCode,
		Features:      features,
		Featured:      p.Featured,
		CreatedAt:     p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:     p.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		createdAtTime: p.CreatedAt,
	}
	if p.Bedrooms.Valid {
		v := p.Bedrooms.Int32
		resp.Bedrooms = &v
	}
	if p.Bathrooms.Valid {
		v := p.Bathrooms.Int32
		resp.Bathrooms = &v
	}
	if p.AreaValue.Valid {
		v := p.AreaValue.String
		resp.AreaValue = &v
	}
	if p.AreaUnit.Valid {
		v := p.AreaUnit.String
		resp.AreaUnit = &v
	}
	if p.Latitude.Valid {
		v := p.Latitude.Float64
		resp.Latitude = &v
	}
	if p.Longitude.Valid {
		v := p.Longitude.Float64
		resp.Longitude = &v
	}
	return resp
}

// round2 rounds to 2 decimal places for display only.
func round2(f float64) float64 {
	return math.Round(f*100) / 100
}
