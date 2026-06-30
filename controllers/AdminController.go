package controllers

import "github.com/beego/beego/v2/server/web"

type AdminController struct {
	web.Controller
}

func (c *AdminController) Prepare() {

	admin := c.Ctx.GetCookie("admin")
	if admin == "" {
		c.Redirect("/login", 302)
		c.StopRun()
		return
	}

}

func (c *AdminController) Index() {
	c.TplName = "admin.html"
}
