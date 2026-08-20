package controllers

import "github.com/beego/beego/v2/server/web"

type HealthController struct {
	web.Controller
}

// Get - GET /health
// Beego memakai auto-routing REST: karena web.Router("/health", &HealthController{})
// didaftarkan tanpa mapping method eksplisit, request GET otomatis diarahkan
// ke method Get() (konvensi Beego sejak v1).
func (c *HealthController) Get() {
	c.Data["json"] = map[string]string{"status": "ok"}
	c.ServeJSON()
}
