package auth

import "fmt"

// CookieSecureForEnv is the single source of truth for the session cookie's
// Secure flag: every environment except local development gets Secure cookies.
// All Set/ClearSessionCookie call sites must use this, never an inline check,
// so the startup safety gate (CheckCookieSafety) evaluates the real code path.
func CookieSecureForEnv(environment string) bool {
	return environment != "development"
}

// CheckCookieSafety fails fast when the server is configured for production
// but session cookies would not be marked Secure. Called on the startup path
// before listening begins; a misconfiguration must refuse to start, not warn.
func CheckCookieSafety(environment string, secure func(string) bool) error {
	if environment == "production" && !secure(environment) {
		return fmt.Errorf(
			"ENVIRONMENT=production but session cookies would not be marked Secure — " +
				"refusing to start. Check the cookie Secure configuration for the production environment",
		)
	}
	return nil
}
