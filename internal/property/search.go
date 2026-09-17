package property

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/townandsea/townandsea/internal/db"
	"github.com/townandsea/townandsea/internal/observe"
)

// searchFilter holds validated search parameters. All filters combine with
// AND semantics; every query variant hardcodes status='published'.
type searchFilter struct {
	priceMin, priceMax        sql.NullString
	listingType, propertyType sql.NullString
	bedroomsMin, bathroomsMin sql.NullInt32
	city, keyword             sql.NullString
	lat, lng, radiusM         sql.NullFloat64
	hasGeo                    bool
	sort                      string // newest|price_asc|price_desc|distance
	limit, offset             int32
}

// parseSearch validates HTTP query params (thin wrapper; logic lives in
// parseSearchParams so saved-search runs reuse the identical validation).
func parseSearch(c echo.Context) (*searchFilter, string) {
	return parseSearchParams(c.QueryParams())
}

// parseSearchParams validates raw values. Shared by the public Search
// endpoint and saved-search execution — one validation, no duplication.
func parseSearchParams(values url.Values) (*searchFilter, string) {
	get := func(key string) string { return strings.TrimSpace(values.Get(key)) }
	f := &searchFilter{sort: "newest", limit: 50}

	if v := get("price_min"); v != "" {
		n, err := strconv.ParseFloat(v, 64)
		if err != nil || n < 0 {
			return nil, "price_min must be a number >= 0"
		}
		f.priceMin = sql.NullString{String: v, Valid: true}
	}
	if v := strings.TrimSpace(values.Get("price_max")); v != "" {
		n, err := strconv.ParseFloat(v, 64)
		if err != nil || n < 0 {
			return nil, "price_max must be a number >= 0"
		}
		f.priceMax = sql.NullString{String: v, Valid: true}
	}
	if f.priceMin.Valid && f.priceMax.Valid {
		lo, _ := strconv.ParseFloat(f.priceMin.String, 64)
		hi, _ := strconv.ParseFloat(f.priceMax.String, 64)
		if lo > hi {
			return nil, "price_min must not exceed price_max"
		}
	}
	if v := strings.ToLower(strings.TrimSpace(values.Get("listing_type"))); v != "" {
		if !validListingTypes[v] {
			return nil, "listing_type must be one of: sale, rent"
		}
		f.listingType = sql.NullString{String: v, Valid: true}
	}
	if v := strings.ToLower(strings.TrimSpace(values.Get("property_type"))); v != "" {
		if !validPropTypes[v] {
			return nil, "property_type must be one of: apartment, house, villa, penthouse, land, commercial"
		}
		f.propertyType = sql.NullString{String: v, Valid: true}
	}
	if v := strings.TrimSpace(values.Get("bedrooms_min")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return nil, "bedrooms_min must be an integer >= 0"
		}
		f.bedroomsMin = sql.NullInt32{Int32: int32(n), Valid: true}
	}
	if v := strings.TrimSpace(values.Get("bathrooms_min")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return nil, "bathrooms_min must be an integer >= 0"
		}
		f.bathroomsMin = sql.NullInt32{Int32: int32(n), Valid: true}
	}
	if v := strings.TrimSpace(values.Get("city")); v != "" {
		f.city = sql.NullString{String: v, Valid: true}
	}
	if v := strings.TrimSpace(values.Get("q")); v != "" {
		f.keyword = sql.NullString{String: v, Valid: true}
	}

	latS := strings.TrimSpace(values.Get("lat"))
	lngS := strings.TrimSpace(values.Get("lng"))
	radS := strings.TrimSpace(values.Get("radius_km"))
	if latS != "" || lngS != "" || radS != "" {
		if latS == "" || lngS == "" || radS == "" {
			return nil, "lat, lng and radius_km must be provided together"
		}
		lat, err := strconv.ParseFloat(latS, 64)
		if err != nil || lat < -90 || lat > 90 {
			return nil, "lat must be between -90 and 90"
		}
		lng, err := strconv.ParseFloat(lngS, 64)
		if err != nil || lng < -180 || lng > 180 {
			return nil, "lng must be between -180 and 180"
		}
		rad, err := strconv.ParseFloat(radS, 64)
		if err != nil || rad <= 0 {
			return nil, "radius_km must be greater than 0"
		}
		f.lat = sql.NullFloat64{Float64: lat, Valid: true}
		f.lng = sql.NullFloat64{Float64: lng, Valid: true}
		f.radiusM = sql.NullFloat64{Float64: rad * 1000, Valid: true}
		f.hasGeo = true
	}

	switch strings.ToLower(strings.TrimSpace(values.Get("sort"))) {
	case "", "newest":
		f.sort = "newest"
	case "price_asc":
		f.sort = "price_asc"
	case "price_desc":
		f.sort = "price_desc"
	case "distance":
		f.sort = "distance"
		if !f.hasGeo {
			f.sort = "newest" // lenient fallback, documented
		}
	default:
		return nil, "sort must be one of: newest, price_asc, price_desc, distance"
	}

	if v := strings.TrimSpace(values.Get("limit")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			f.limit = int32(n)
		}
	}
	if v := strings.TrimSpace(values.Get("offset")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			f.offset = int32(n)
		}
	}
	return f, ""
}

// rowToProperty converts search Row structs (identical shape to db.Property
// minus the internal location column) so the shared toResp/currency path is
// reused exactly, not duplicated. Explicit field list — no reflection, no
// generics tricks (Go methods may not introduce type parameters, and field
// access on type parameters is not permitted either).
func rowToProperty(
	id, agentID uuid.UUID,
	title, description, listingType, status, propertyType string,
	priceAmount, priceCurrency string,
	bedrooms, bathrooms sql.NullInt32,
	areaValue, areaUnit sql.NullString,
	addressLine, city, region, country, postalCode string,
	latitude, longitude sql.NullFloat64,
	features json.RawMessage,
	createdAt, updatedAt time.Time,
	featured bool,
) db.Property {
	return db.Property{
		ID: id, AgentID: agentID, Title: title, Description: description,
		ListingType: listingType, Status: status, PropertyType: propertyType,
		PriceAmount: priceAmount, PriceCurrency: priceCurrency,
		Bedrooms: bedrooms, Bathrooms: bathrooms,
		AreaValue: areaValue, AreaUnit: areaUnit,
		AddressLine: addressLine, City: city, Region: region,
		Country: country, PostalCode: postalCode,
		Latitude: latitude, Longitude: longitude,
		Features: features, CreatedAt: createdAt, UpdatedAt: updatedAt,
		Featured: featured,
	}
}

// mapSearchRows maps the non-distance search variants (three distinct Row
// types with identical fields) through rowToProperty + currency conversion.
func mapSearchRows(h *Handler, ctx context.Context, currency string, rows interface{}) []propertyResponse {
	out := []propertyResponse{}
	mapOne := func(p db.Property) propertyResponse {
		return h.toRespWithCurrency(ctx, currency, p)
	}
	switch rs := rows.(type) {
	case []db.SearchPropertiesRow:
		for _, r := range rs {
			out = append(out, mapOne(rowToProperty(
				r.ID, r.AgentID, r.Title, r.Description, r.ListingType, r.Status, r.PropertyType,
				r.PriceAmount, r.PriceCurrency, r.Bedrooms, r.Bathrooms, r.AreaValue, r.AreaUnit,
				r.AddressLine, r.City, r.Region, r.Country, r.PostalCode, r.Latitude, r.Longitude,
				r.Features, r.CreatedAt, r.UpdatedAt, r.Featured,
			)))
		}
	case []db.SearchPropertiesByPriceAscRow:
		for _, r := range rs {
			out = append(out, mapOne(rowToProperty(
				r.ID, r.AgentID, r.Title, r.Description, r.ListingType, r.Status, r.PropertyType,
				r.PriceAmount, r.PriceCurrency, r.Bedrooms, r.Bathrooms, r.AreaValue, r.AreaUnit,
				r.AddressLine, r.City, r.Region, r.Country, r.PostalCode, r.Latitude, r.Longitude,
				r.Features, r.CreatedAt, r.UpdatedAt, r.Featured,
			)))
		}
	case []db.SearchPropertiesByPriceDescRow:
		for _, r := range rs {
			out = append(out, mapOne(rowToProperty(
				r.ID, r.AgentID, r.Title, r.Description, r.ListingType, r.Status, r.PropertyType,
				r.PriceAmount, r.PriceCurrency, r.Bedrooms, r.Bathrooms, r.AreaValue, r.AreaUnit,
				r.AddressLine, r.City, r.Region, r.Country, r.PostalCode, r.Latitude, r.Longitude,
				r.Features, r.CreatedAt, r.UpdatedAt, r.Featured,
			)))
		}
	}
	return h.attachCovers(ctx, out)
}

// Search GET /api/v1/properties/search — public, published-only, combinable
// filters + keyword + radius. New endpoint; the Stage-02 list endpoint is
// untouched. Geo present → distance variant ordered by distance; otherwise
// the requested static sort variant.
func (h *Handler) Search(c echo.Context) error {
	f, msg := parseSearch(c)
	if msg != "" {
		return observe.RespondError(c, http.StatusBadRequest, msg, nil)
	}
	ctx := c.Request().Context()
	out, sortUsed, err := h.execSearch(ctx, f, c.QueryParam("currency"))
	if err != nil {
		return observe.RespondError(c, http.StatusInternalServerError, "internal error", err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"properties": out, "limit": f.limit, "offset": f.offset, "sort": sortUsed,
	})
}

// execSearch runs a validated filter without HTTP concerns. Shared by the
// public Search endpoint and saved-search execution (Stage-10) — one code
// path, not duplicated logic.
func (h *Handler) execSearch(ctx context.Context, f *searchFilter, currency string) ([]propertyResponse, string, error) {
	if f.hasGeo {
		rows, err := h.q.SearchPropertiesByDistance(ctx, db.SearchPropertiesByDistanceParams{
			Limit: f.limit, Offset: f.offset,
			Lng: f.lng, Lat: f.lat, RadiusM: f.radiusM,
			PriceMin: f.priceMin, PriceMax: f.priceMax,
			ListingType: f.listingType, PropertyType: f.propertyType,
			BedroomsMin: f.bedroomsMin, BathroomsMin: f.bathroomsMin,
			City: f.city, Keyword: f.keyword,
		})
		if err != nil {
			return nil, "", err
		}
		out := make([]propertyResponse, 0, len(rows))
		for _, r := range rows {
			p := rowToProperty(
				r.ID, r.AgentID, r.Title, r.Description, r.ListingType, r.Status, r.PropertyType,
				r.PriceAmount, r.PriceCurrency, r.Bedrooms, r.Bathrooms, r.AreaValue, r.AreaUnit,
				r.AddressLine, r.City, r.Region, r.Country, r.PostalCode, r.Latitude, r.Longitude,
				r.Features, r.CreatedAt, r.UpdatedAt, r.Featured,
			)
			resp := h.toRespWithCurrency(ctx, currency, p)
			d := r.DistanceMeters
			resp.DistanceMeters = &d
			out = append(out, resp)
		}
		out = h.attachCovers(ctx, out)
		return out, "distance", nil
	}

	var out []propertyResponse
	sortUsed := f.sort
	var err error
	switch f.sort {
	case "price_asc":
		var rows []db.SearchPropertiesByPriceAscRow
		rows, err = h.q.SearchPropertiesByPriceAsc(ctx, db.SearchPropertiesByPriceAscParams{
			Limit: f.limit, Offset: f.offset,
			PriceMin: f.priceMin, PriceMax: f.priceMax,
			ListingType: f.listingType, PropertyType: f.propertyType,
			BedroomsMin: f.bedroomsMin, BathroomsMin: f.bathroomsMin,
			City: f.city, Keyword: f.keyword,
		})
		if err == nil {
			out = mapSearchRows(h, ctx, currency, rows)
		}
	case "price_desc":
		var rows []db.SearchPropertiesByPriceDescRow
		rows, err = h.q.SearchPropertiesByPriceDesc(ctx, db.SearchPropertiesByPriceDescParams{
			Limit: f.limit, Offset: f.offset,
			PriceMin: f.priceMin, PriceMax: f.priceMax,
			ListingType: f.listingType, PropertyType: f.propertyType,
			BedroomsMin: f.bedroomsMin, BathroomsMin: f.bathroomsMin,
			City: f.city, Keyword: f.keyword,
		})
		if err == nil {
			out = mapSearchRows(h, ctx, currency, rows)
		}
	default:
		var rows []db.SearchPropertiesRow
		rows, err = h.q.SearchProperties(ctx, db.SearchPropertiesParams{
			Limit: f.limit, Offset: f.offset,
			PriceMin: f.priceMin, PriceMax: f.priceMax,
			ListingType: f.listingType, PropertyType: f.propertyType,
			BedroomsMin: f.bedroomsMin, BathroomsMin: f.bathroomsMin,
			City: f.city, Keyword: f.keyword,
		})
		if err == nil {
			out = mapSearchRows(h, ctx, currency, rows)
		}
	}
	if err != nil {
		return nil, "", err
	}
	return out, sortUsed, nil
}
