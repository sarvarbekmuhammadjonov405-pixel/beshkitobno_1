package controllers

import (
	"github.com/beego/beego/v2/server/web"
)

type LogoutController struct {
	web.Controller
}

func (c *LogoutController) ExitApp() {

	c.Ctx.SetCookie("admin", "", -1)

	c.Redirect("/", 302)
	return
}
