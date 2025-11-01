package utils

import (
	"crypto/rand"
	"encoding/base64"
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

func GetCookieConfig(name, value string, maxAge int) *CookieConfig {
	cfg := &CookieConfig{
		Name:     name,
		Value:    value,
		MaxAge:   maxAge,
		Path:     "/",
		HTTPOnly: true,
	}
	cfg.Domain = os.Getenv("COOKIE_DOMAIN")
	cfg.Secure = strings.ToLower(os.Getenv("COOKIE_SECURE")) == "true"

	sameSite := os.Getenv("COOKIE_SAME_SITE")
	if sameSite == "" {
		sameSite = "Lax"
	}
	cfg.SameSite = sameSite
	return cfg
}


func GetRefreshTokenExpiry() time.Duration {
	days, _ := strconv.Atoi(os.Getenv("REFRESH_TOKEN_TTL_DAY"))
	if days == 0 {
		days = 7
	}
	return time.Duration(days) * 24 * time.Hour
}

func SetRefreshTokenCookie(c *fiber.Ctx, token string) {
	ttl := GetRefreshTokenExpiry()
	cfg := GetCookieConfig("refresh_token", token, int(ttl.Seconds()))

	ck := &fiber.Cookie{
		Name:     cfg.Name,
		Value:    cfg.Value,
		Path:     "/api/auth", // จำกัดขอบเขตเฉพาะกลุ่ม auth
		HTTPOnly: cfg.HTTPOnly,
		Secure:   cfg.Secure,
		SameSite: cfg.SameSite,
		MaxAge:   cfg.MaxAge,
		Expires:  time.Now().Add(ttl),
	}
	if cfg.Domain != "" {
		ck.Domain = cfg.Domain
	}
	c.Cookie(ck)
}

// ClearRefreshTokenCookie — ล้าง refresh token cookie ให้เกลี้ยง
func ClearRefreshTokenCookie(c *fiber.Ctx) {
	cfg := GetCookieConfig("refresh_token", "", 0)
	c.Cookie(&fiber.Cookie{
		Name:     cfg.Name,
		Value:    "",
		Path:     "/api/auth",
		HTTPOnly: cfg.HTTPOnly,
		Secure:   cfg.Secure,
		SameSite: cfg.SameSite,
		MaxAge:   0,
		Expires:  time.Unix(0, 0),
		Domain:   cfg.Domain,
	})
}

func GetRefreshTokenFromCookie(c *fiber.Ctx) string {
	return c.Cookies("refresh_token")
}

func randomCSRFToken(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func SetCSRFCookie(c *fiber.Ctx) string {
	ttl := GetRefreshTokenExpiry()
	token := randomCSRFToken(16)

	cfg := GetCookieConfig("csrf_token", token, int(ttl.Seconds()))
	ck := &fiber.Cookie{
		Name:     cfg.Name,
		Value:    cfg.Value,
		Path:     "/",     
		HTTPOnly: false,   
		Secure:   cfg.Secure,
		SameSite: cfg.SameSite,
		MaxAge:   cfg.MaxAge,
		Expires:  time.Now().Add(ttl),
	}
	if cfg.Domain != "" {
		ck.Domain = cfg.Domain
	}
	c.Cookie(ck)
	return token
}

func ClearCSRFCookie(c *fiber.Ctx) {
	cfg := GetCookieConfig("csrf_token", "", 0)
	c.Cookie(&fiber.Cookie{
		Name:     cfg.Name,
		Value:    "",
		Path:     "/",
		HTTPOnly: false,
		Secure:   cfg.Secure,
		SameSite: cfg.SameSite,
		MaxAge:   0,
		Expires:  time.Unix(0, 0),
		Domain:   cfg.Domain,
	})
}

func GetCSRFFromCookie(c *fiber.Ctx) string {
	return c.Cookies("csrf_token")
}

func CheckCSRF(c *fiber.Ctx) bool {
	cookie := GetCSRFFromCookie(c)
	header := c.Get("X-CSRF-Token")
	if cookie == "" || header == "" {
		return false
	}
	return cookie == header
}


func IsProduction() bool {
	return os.Getenv("GO_ENV") == "production"
}

func IsCrossDomain() bool {
	return strings.ToLower(os.Getenv("CROSS_DOMAIN")) == "true"
}

func GetAllowedOrigins() []string {
	raw := os.Getenv("ALLOWED_ORIGINS")
	if raw == "" {
		return []string{"http://localhost:3000"}
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
