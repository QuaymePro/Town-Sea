//go:build integration

package property

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/labstack/echo/v4"
	_ "github.com/lib/pq"
)

// Hand-checked geography (center: Monte-Carlo Casino 43.7390, 7.4270):
// NEAR (43.7400, 7.4280): dlat ~111m, dlng ~80m -> ~137m from center.
// MID  (43.7450, 7.4350): dlat ~667m, dlng ~578m -> ~883m from center.
// FAR  (43.7034, 7.2663 = Nice): ~12.3km from center.

const searchCenter = "lat=43.7390&lng=7.4270"

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres@localhost:5432/townandsea?sslmode=disable"
	}
	sqlDB, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("ping db: %v", err)
	}
	return sqlDB
}

func createSearchProperty(t *testing.T, e *echo.Echo, token, body string) string {
	t.Helper()
	rec := doReq(e, "POST", "/api/v1/properties", body, token)
	if rec.Code != 201 {
		t.Fatalf("create property: %d %s", rec.Code, rec.Body.String())
	}
	var created map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	id, _ := created["id"].(string)
	if id == "" {
		t.Fatalf("no id in %s", rec.Body.String())
	}
	return id
}

func searchIDs(t *testing.T, e *echo.Echo, query string) []map[string]interface{} {
	t.Helper()
	rec := doReq(e, "GET", "/api/v1/properties/search"+query, "", "")
	if rec.Code != 200 {
		t.Fatalf("search %q: %d %s", query, rec.Code, rec.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	raw, _ := resp["properties"].([]interface{})
	out := make([]map[string]interface{}, 0, len(raw))
	for _, p := range raw {
		out = append(out, p.(map[string]interface{}))
	}
	return out
}

func idSet(props []map[string]interface{}) map[string]bool {
	s := map[string]bool{}
	for _, p := range props {
		s[p["id"].(string)] = true
	}
	return s
}

// mkProp builds a property JSON body. Arg order: title, desc, listing,
// ptype, price, curr, status, beds, city, country, lat, lng.
func mkProp(title, desc, listing, ptype, price, curr, status, beds, city, country, lat, lng string) string {
	return fmt.Sprintf(`{"title":%q,"description":%q,"listing_type":%q,"status":%q,"property_type":%q,`+
		`"price_amount":%s,"price_currency":%q,"bedrooms":%s,"bathrooms":2,`+
		`"address_line":"1 Ave","city":%q,"country":%q,"latitude":%s,"longitude":%s}`,
		title, desc, listing, status, ptype, price, curr, beds, city, country, lat, lng)
}

// seedSearchProperties creates 4 published + 1 draft property and returns ids.
func seedSearchProperties(t *testing.T, e *echo.Echo, agent string) map[string]string {
	t.Helper()
	ids := map[string]string{}
	ids["near"] = createSearchProperty(t, e, agent, mkProp(
		"Seaside Villa Monaco", "Sunny villa near the casino.", "sale", "villa",
		"2500000", "USD", "published", "4", "Monaco", "Monaco", "43.7400", "7.4280"))
	ids["mid"] = createSearchProperty(t, e, agent, mkProp(
		"Bay Apartment with Terrace", "Bright apartment, sea terrace.", "rent", "apartment",
		"8000", "EUR", "published", "2", "Monaco", "Monaco", "43.7450", "7.4350"))
	ids["far"] = createSearchProperty(t, e, agent, mkProp(
		"Nice Hillside Villa", "Large villa with garden.", "sale", "house",
		"5000000", "USD", "published", "6", "Nice", "France", "43.7034", "7.2663"))
	ids["land"] = createSearchProperty(t, e, agent, mkProp(
		"Hillside Land Plot", "Buildable land plot.", "sale", "land",
		"900000", "USD", "published", "null", "Monaco", "Monaco", "43.7500", "7.4200"))
	ids["draft"] = createSearchProperty(t, e, agent, mkProp(
		"Hidden Draft Villa", "Not yet public villa.", "sale", "villa",
		"100000", "USD", "draft", "1", "Monaco", "Monaco", "43.7395", "7.4275"))
	return ids
}

func TestRadiusSearch(t *testing.T) {
	q, cfg, cleanup := testSetup(t)
	defer cleanup()
	e := newEcho(t, q, cfg)
	sqlDB := openTestDB(t)
	defer sqlDB.Close()
	agent := registerToken(t, e, sqlDB, "geo@example.com", "password123", "Geo", "agent")
	ids := seedSearchProperties(t, e, agent)

	// Trigger sync: location populated on create.
	var loc string
	if err := sqlDB.QueryRow(`SELECT ST_AsText(location) FROM properties WHERE id=$1`, ids["near"]).Scan(&loc); err != nil {
		t.Fatalf("location read: %v", err)
	}
	if len(loc) < 12 || loc[:6] != "POINT(" {
		t.Fatalf("location not populated: %q", loc)
	}
	// lon-first order check: POINT(7.428 43.74...
	if loc != "POINT(7.428 43.74)" {
		t.Fatalf("ST_MakePoint order wrong, got %q want POINT(7.428 43.74)", loc)
	}

	// 0.2km -> only NEAR (137m in, 883m out).
	got := searchIDs(t, e, "?"+searchCenter+"&radius_km=0.2")
	if s := idSet(got); len(s) != 1 || !s[ids["near"]] {
		t.Fatalf("0.2km radius wrong: %v", s)
	}

	// 1km -> NEAR + MID, distance-ordered, FAR excluded.
	got = searchIDs(t, e, "?"+searchCenter+"&radius_km=1&sort=distance")
	if len(got) != 2 || got[0]["id"] != ids["near"] || got[1]["id"] != ids["mid"] {
		t.Fatalf("1km radius/order wrong: %v", got)
	}
	d0 := got[0]["distance_meters"].(float64)
	d1 := got[1]["distance_meters"].(float64)
	if d0 <= 0 || d1 <= d0 {
		t.Fatalf("distances not ascending positive: %v %v", d0, d1)
	}
	if d0 < 100 || d0 > 200 {
		t.Fatalf("NEAR distance %v m, hand-check says ~137m", d0)
	}
	if d1 < 700 || d1 > 1100 {
		t.Fatalf("MID distance %v m, hand-check says ~883m", d1)
	}

	// 20km radius: all four published (land at ~1.3km is inside too).
	got = searchIDs(t, e, "?"+searchCenter+"&radius_km=20")
	if s := idSet(got); len(s) != 4 || !s[ids["near"]] || !s[ids["mid"]] || !s[ids["far"]] || !s[ids["land"]] {
		t.Fatalf("20km radius wrong: %v", s)
	}
	// Draft (~70m from center, well inside) never appears.
	for _, p := range got {
		if p["id"] == ids["draft"] {
			t.Fatalf("draft leaked into radius search")
		}
	}
}

func TestStructuredFilters(t *testing.T) {
	q, cfg, cleanup := testSetup(t)
	defer cleanup()
	e := newEcho(t, q, cfg)
	sqlDB := openTestDB(t)
	defer sqlDB.Close()
	agent := registerToken(t, e, sqlDB, "flt@example.com", "password123", "Flt", "agent")
	ids := seedSearchProperties(t, e, agent)

	// Price range (nominal canonical amounts): 800k-3M -> near + land.
	got := searchIDs(t, e, "?price_min=800000&price_max=3000000")
	if s := idSet(got); len(s) != 2 || !s[ids["near"]] || !s[ids["land"]] {
		t.Fatalf("price range wrong: %v", s)
	}
	// listing_type=rent -> mid only.
	got = searchIDs(t, e, "?listing_type=rent")
	if s := idSet(got); len(s) != 1 || !s[ids["mid"]] {
		t.Fatalf("listing_type wrong: %v", s)
	}
	// property_type=land -> land only.
	got = searchIDs(t, e, "?property_type=land")
	if s := idSet(got); len(s) != 1 || !s[ids["land"]] {
		t.Fatalf("property_type wrong: %v", s)
	}
	// bedrooms_min=3 -> near(4) + far(6); land NULL-bedrooms excluded.
	got = searchIDs(t, e, "?bedrooms_min=3")
	if s := idSet(got); len(s) != 2 || !s[ids["near"]] || !s[ids["far"]] {
		t.Fatalf("bedrooms_min wrong: %v", s)
	}
	// city partial + case-insensitive: "mona" -> Monaco three; "NICE" -> far.
	got = searchIDs(t, e, "?city=mona")
	if s := idSet(got); len(s) != 3 || s[ids["far"]] {
		t.Fatalf("city partial wrong: %v", s)
	}
	got = searchIDs(t, e, "?city=NICE")
	if s := idSet(got); len(s) != 1 || !s[ids["far"]] {
		t.Fatalf("city case-insensitive wrong: %v", s)
	}
	// keyword: "villa" (title) -> near + far; "terrace" (description) -> mid.
	got = searchIDs(t, e, "?q=villa")
	if s := idSet(got); len(s) != 2 || !s[ids["near"]] || !s[ids["far"]] {
		t.Fatalf("keyword title wrong: %v", s)
	}
	got = searchIDs(t, e, "?q=TERRACE")
	if s := idSet(got); len(s) != 1 || !s[ids["mid"]] {
		t.Fatalf("keyword description/case wrong: %v", s)
	}
	// Combined: sale + Monaco + max 1M -> land only (strict subset).
	got = searchIDs(t, e, "?listing_type=sale&city=Monaco&price_max=1000000")
	if s := idSet(got); len(s) != 1 || !s[ids["land"]] {
		t.Fatalf("combined filters wrong: %v", s)
	}
	// Kitchen-sink incl. radius+keyword: draft matches everything but must not leak.
	got = searchIDs(t, e, "?"+searchCenter+"&radius_km=5&q=villa&city=Monaco&listing_type=sale&price_min=50000&price_max=3000000")
	for _, p := range got {
		if p["id"] == ids["draft"] {
			t.Fatalf("draft leaked under full combination")
		}
	}
	if s := idSet(got); !s[ids["near"]] {
		t.Fatalf("kitchen-sink should include near: %v", s)
	}
}

func TestSearchSortValidateCurrencyPaging(t *testing.T) {
	q, cfg, cleanup := testSetup(t)
	defer cleanup()
	e := newEcho(t, q, cfg)
	sqlDB := openTestDB(t)
	defer sqlDB.Close()
	agent := registerToken(t, e, sqlDB, "srt@example.com", "password123", "Srt", "agent")
	seedSearchProperties(t, e, agent)

	// price_asc nominal: mid(8000 EUR) < land(900k) < near(2.5M) < far(5M).
	got := searchIDs(t, e, "?sort=price_asc&limit=100")
	want := []string{"Bay Apartment with Terrace", "Hillside Land Plot", "Seaside Villa Monaco", "Nice Hillside Villa"}
	if len(got) != 4 {
		t.Fatalf("expected 4, got %d", len(got))
	}
	for i, w := range want {
		if got[i]["title"] != w {
			t.Fatalf("price_asc order wrong at %d: %v", i, got[i]["title"])
		}
	}
	// price_desc reversed.
	got = searchIDs(t, e, "?sort=price_desc&limit=100")
	for i, w := range want {
		if got[3-i]["title"] != w {
			t.Fatalf("price_desc order wrong: %v", got[0]["title"])
		}
	}
	// sort=distance without center -> lenient newest fallback.
	rec := doReq(e, "GET", "/api/v1/properties/search?sort=distance", "", "")
	if rec.Code != 200 {
		t.Fatalf("distance-without-center should fall back, got %d", rec.Code)
	}
	var resp map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp["sort"] != "newest" {
		t.Fatalf("fallback sort should be newest: %v", resp["sort"])
	}
	// Validation errors.
	for _, query := range []string{
		"?lat=43.7", "?lat=43.7&lng=7.4", "?lat=43.7&lng=7.4&radius_km=0",
		"?lat=99&lng=7.4&radius_km=1", "?price_min=5&price_max=1",
		"?listing_type=lease", "?property_type=castle", "?sort=bogus",
		"?bedrooms_min=-1",
	} {
		if rec := doReq(e, "GET", "/api/v1/properties/search"+query, "", ""); rec.Code != 400 {
			t.Fatalf("query %q should be 400, got %d %s", query, rec.Code, rec.Body.String())
		}
	}
	// Currency conversion reused on results: near is USD -> EUR = 2.5M*0.92.
	got = searchIDs(t, e, "?city=Monaco&listing_type=sale&price_min=2000000&currency=EUR")
	if len(got) != 1 {
		t.Fatalf("currency filter set wrong: %v", got)
	}
	dp := got[0]["display_price"].(map[string]interface{})
	if dp["currency"] != "EUR" || dp["amount"].(float64) != 2300000 {
		t.Fatalf("display conversion wrong: %v", dp)
	}
	// Pagination narrows first: 4 published total; page 2 of size 2.
	p1 := searchIDs(t, e, "?limit=2&offset=0&sort=price_asc")
	p2 := searchIDs(t, e, "?limit=2&offset=2&sort=price_asc")
	if len(p1) != 2 || len(p2) != 2 || p1[0]["id"] == p2[0]["id"] {
		t.Fatalf("pagination wrong: %v %v", p1, p2)
	}
	// Pagination on narrowed set: rent-only has 1 -> offset 1 is empty.
	p3 := searchIDs(t, e, "?listing_type=rent&limit=2&offset=1")
	if len(p3) != 0 {
		t.Fatalf("narrowed pagination wrong: %v", p3)
	}
}

func TestTriggerSyncOnUpdate(t *testing.T) {
	q, cfg, cleanup := testSetup(t)
	defer cleanup()
	e := newEcho(t, q, cfg)
	sqlDB := openTestDB(t)
	defer sqlDB.Close()
	agent := registerToken(t, e, sqlDB, "trg@example.com", "password123", "Trg", "agent")
	ids := seedSearchProperties(t, e, agent)

	// Move MID to Nice coordinates via PUT; location must follow.
	put := `{"title":"Bay Apartment with Terrace","description":"Bright.","listing_type":"rent",` +
		`"status":"published","property_type":"apartment","price_amount":8000,"price_currency":"EUR",` +
		`"bedrooms":2,"bathrooms":1,"address_line":"1 Ave","city":"Nice","country":"France",` +
		`"latitude":43.7034,"longitude":7.2663}`
	if rec := doReq(e, "PUT", "/api/v1/properties/"+ids["mid"], put, agent); rec.Code != 200 {
		t.Fatalf("update: %d %s", rec.Code, rec.Body.String())
	}
	var loc string
	if err := sqlDB.QueryRow(`SELECT ST_AsText(location) FROM properties WHERE id=$1`, ids["mid"]).Scan(&loc); err != nil {
		t.Fatalf("location: %v", err)
	}
	if loc != "POINT(7.2663 43.7034)" {
		t.Fatalf("trigger did not sync on update: %q", loc)
	}
	// Clearing lat/lng NULLs the location.
	put2 := `{"title":"Bay Apartment with Terrace","description":"Bright.","listing_type":"rent",` +
		`"status":"published","property_type":"apartment","price_amount":8000,"price_currency":"EUR",` +
		`"bedrooms":2,"bathrooms":1,"address_line":"1 Ave","city":"Nice","country":"France"}`
	if rec := doReq(e, "PUT", "/api/v1/properties/"+ids["mid"], put2, agent); rec.Code != 200 {
		t.Fatalf("update2: %d %s", rec.Code, rec.Body.String())
	}
	var locNull bool
	if err := sqlDB.QueryRow(`SELECT location IS NULL FROM properties WHERE id=$1`, ids["mid"]).Scan(&locNull); err != nil || !locNull {
		t.Fatalf("location should be NULL after clearing coords: %v %v", locNull, err)
	}
}
