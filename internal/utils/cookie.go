package utils

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type CookieConfig struct {
	Name     string
	Value    string
	MaxAge   int
	Path     string
	Domain   string
	Secure   bool
	HTTPOnly bool
	SameSite string
}

// GetCookieConfig returns cookie configuration based on environment variables
func GetCookieConfig(name, value string, maxAge int) *CookieConfig {
	config := &CookieConfig{
		Name:     name,
		Value:    value,
		MaxAge:   maxAge,
		Path:     "/",
		HTTPOnly: true,
	}

	config.Domain = os.Getenv("COOKIE_DOMAIN")
	secureStr := os.Getenv("COOKIE_SECURE")
	config.Secure = strings.ToLower(secureStr) == "true"
	sameSite := os.Getenv("COOKIE_SAME_SITE")
	if sameSite == "" {
		sameSite = "Lax" // default
	}
	config.SameSite = sameSite

	return config
}

// SetRefreshTokenCookie sets refresh token cookie with proper security
func SetRefreshTokenCookie(c *fiber.Ctx, refreshToken string) {
	refreshTokenExpiry := GetRefreshTokenExpiry()
	maxAgeSeconds := int(refreshTokenExpiry.Seconds())

	config := GetCookieConfig("refresh_token", refreshToken, maxAgeSeconds)

	cookie := &fiber.Cookie{
		Name:     config.Name,
		Value:    config.Value,
		MaxAge:   config.MaxAge,
		Path:     config.Path,
		Domain:   config.Domain,
		Secure:   config.Secure,
		HTTPOnly: config.HTTPOnly,
		SameSite: config.SameSite,
	}

	c.Cookie(cookie)
}

// ClearRefreshTokenCookie clears refresh token cookie properly
func ClearRefreshTokenCookie(c *fiber.Ctx) {
	config := GetCookieConfig("refresh_token", "", -1)

	cookie := &fiber.Cookie{
		Name:     config.Name,
		Value:    "",
		MaxAge:   -1, // ลบ cookie
		Path:     config.Path,
		Domain:   config.Domain,
		Secure:   config.Secure,
		HTTPOnly: config.HTTPOnly,
		SameSite: config.SameSite,
	}

	c.Cookie(cookie)
}

// GetRefreshTokenExpiry returns refresh token expiry duration from env
func GetRefreshTokenExpiry() time.Duration {
	days, _ := strconv.Atoi(os.Getenv("REFRESH_TOKEN_TTL_DAY"))
	if days == 0 {
		days = 7 // default 7 days
	}
	return time.Duration(days) * 24 * time.Hour
}

// GetRefreshTokenFromCookie extracts refresh token from cookie
func GetRefreshTokenFromCookie(c *fiber.Ctx) string {
	return c.Cookies("refresh_token")
}

// IsProduction checks if running in production environment
func IsProduction() bool {
	return os.Getenv("GO_ENV") == "production"
}

// IsCrossDomain checks if cross-domain is enabled
func IsCrossDomain() bool {
	crossDomain := os.Getenv("CROSS_DOMAIN")
	return strings.ToLower(crossDomain) == "true"
}

// GetAllowedOrigins returns allowed origins from env
func GetAllowedOrigins() []string {
	origins := os.Getenv("ALLOWED_ORIGINS")
	if origins == "" {
		return []string{"http://localhost:3000"}
	}
	return strings.Split(origins, ",")
}
