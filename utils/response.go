package utils

import "github.com/beego/beego/v2/server/web"

// Response adalah bentuk standar semua response API.
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// Success dan Fail menerima *web.Controller (bukan http.ResponseWriter atau
// context khusus seperti di framework lain) karena di Beego, penulisan
// response dilakukan lewat c.Data["json"] + c.ServeJSON() milik Controller.
func Success(c *web.Controller, status int, message string, data interface{}) {
	c.Ctx.Output.SetStatus(status)
	c.Data["json"] = Response{Success: true, Message: message, Data: data}
	c.ServeJSON()
}

func Fail(c *web.Controller, status int, message string) {
	c.Ctx.Output.SetStatus(status)
	c.Data["json"] = Response{Success: false, Error: message}
	c.ServeJSON()
}
