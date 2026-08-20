package routers

import (
	"github.com/beego/beego/v2/server/web"

	"go-rest-api-beego/controllers"
)

// Init mendaftarkan seluruh endpoint. Dipanggil sekali dari main() sebelum
// server dijalankan.
//
// Beego membuat instance controller BARU per-request lewat reflection, jadi
// controller di sini cukup didaftarkan sebagai &Controller{} kosong --
// dependency (koneksi DB) diakses lewat config.DB (lihat config/database.go),
// bukan lewat field struct seperti di skeleton lain.
func Init() {
	web.Router("/health", &controllers.HealthController{})

	ns := web.NewNamespace("/api",
		web.NSNamespace("/auth",
			web.NSRouter("/register", &controllers.AuthController{}, "post:Register"),
			web.NSRouter("/login", &controllers.AuthController{}, "post:Login"),
			web.NSRouter("/me", &controllers.AuthController{}, "get:Me"),
		),
		web.NSNamespace("/items",
			// Read: publik (List & Get tidak memanggil middleware.RequireAuth).
			// Write: wajib login, dicek lewat guard clause di awal masing-masing
			// action (Create/Update/Delete) -- lihat controllers/item_controller.go.
			web.NSRouter("/", &controllers.ItemController{}, "get:List;post:Create"),
			web.NSRouter("/:id", &controllers.ItemController{}, "get:Get;put:Update;delete:Delete"),
		),
	)

	web.AddNamespace(ns)
}
