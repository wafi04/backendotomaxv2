package cookies

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

func SetTokenToCookie(c *fiber.Ctx, name, token, origin string, isProduction bool) {
	forceProduction := isProduction || strings.Contains(origin, "zilog.my.id")

	cookie := &fiber.Cookie{
		Name:     name,
		Value:    token,
		Path:     "/",
		HTTPOnly: true,
		MaxAge:   24 * 60 * 60,
	}

	if forceProduction {
		cleanDomain := extractCleanDomain(origin)
		cookie.Secure = true
		if cleanDomain != "" && cleanDomain != "localhost" && cleanDomain != "127.0.0.1" {
			if strings.Contains(cleanDomain, "zilog.my.id") {
				cookie.Domain = ".zilog.my.id"
				cookie.SameSite = "None"
			} else {
				cookie.Domain = cleanDomain
				cookie.SameSite = "Lax"
			}
		} else {
			cookie.SameSite = "Lax"
			cookie.Secure = false
		}
	} else {
		cookie.Secure = false
		cookie.SameSite = "Lax"
	}

	c.Cookie(cookie)

}

func DeleteTokenCookie(c *fiber.Ctx, name, origin string, isProduction bool) {
	// Force production mode for zilog.my.id domains
	forceProduction := isProduction || strings.Contains(origin, "zilog.my.id")

	cookie := &fiber.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		HTTPOnly: true,
		MaxAge:   24 * 60 * 60, // 24 hours
	}

	if forceProduction {
		cleanDomain := extractCleanDomain(origin)

		// Always set Secure=true for production/HTTPS
		cookie.Secure = true

		if cleanDomain != "" && cleanDomain != "localhost" && cleanDomain != "127.0.0.1" {
			if strings.Contains(cleanDomain, "zilog.my.id") {
				cookie.Domain = ".zilog.my.id"
				cookie.SameSite = "None"
			} else {
				cookie.Domain = cleanDomain
				cookie.SameSite = "Lax"
			}
		} else {
			// Localhost fallback
			cookie.SameSite = "Lax"
			cookie.Secure = false
		}
	} else {
		// Development settings
		cookie.Secure = false
		cookie.SameSite = "Lax"
	}

	c.Cookie(cookie)
}

func extractCleanDomain(origin string) string {
	if origin == "" {
		return ""
	}

	domain := strings.TrimPrefix(origin, "https://")
	domain = strings.TrimPrefix(domain, "http://")

	// Remove port if present
	if colonIndex := strings.Index(domain, ":"); colonIndex != -1 {
		domain = domain[:colonIndex]
	}

	// Remove path if present
	if slashIndex := strings.Index(domain, "/"); slashIndex != -1 {
		domain = domain[:slashIndex]
	}

	return domain
}
