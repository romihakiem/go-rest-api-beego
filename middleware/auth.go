package middleware

import (
	"net/http"
	"strings"

	"github.com/beego/beego/v2/server/web"

	"go-rest-api-beego/utils"
)

// RequireAuth memvalidasi header "Authorization: Bearer <token>" langsung di
// awal action controller yang butuh login, lalu mengembalikan userID & role.
//
// Beego mendaftarkan beberapa HTTP method ke controller yang SAMA dalam satu
// baris router (contoh: "get:List;post:Create" di ItemController), jadi
// proteksi tidak bisa dipasang di level router seperti middleware di
// Gin/Echo/Fiber -- harus dipanggil sebagai guard clause di awal action yang
// memang butuh login:
//
//	userID, role, ok := middleware.RequireAuth(&c.Controller)
//	if !ok {
//	    return // response error sudah dikirim oleh RequireAuth, action berhenti di sini
//	}
func RequireAuth(c *web.Controller) (userID uint, role string, ok bool) {
	authHeader := c.Ctx.Input.Header("Authorization")
	if authHeader == "" {
		utils.Fail(c, http.StatusUnauthorized, "Authorization header is required")
		return 0, "", false
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		utils.Fail(c, http.StatusUnauthorized, "Invalid authorization header format")
		return 0, "", false
	}

	claims, err := utils.ParseToken(parts[1])
	if err != nil {
		utils.Fail(c, http.StatusUnauthorized, "Invalid or expired token")
		return 0, "", false
	}

	return claims.UserID, claims.Role, true
}

// RequireAdmin dipanggil SETELAH RequireAuth untuk memastikan role == "admin".
func RequireAdmin(c *web.Controller, role string) bool {
	if role != "admin" {
		utils.Fail(c, http.StatusForbidden, "Admin access required")
		return false
	}
	return true
}
