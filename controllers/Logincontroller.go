package controllers

import (
	"beshkitob_no1/database"
	"beshkitob_no1/models"
	"github.com/beego/beego/v2/server/web"
)

type LoginController struct {
	web.Controller
}

func (c *LoginController) Prepare() {
	admin := c.Ctx.GetCookie("admin")
	if admin != "" {
		c.Redirect("/admin", 302)
		c.StopRun()
		return
	}
}

func (c *LoginController) Index() {
	c.TplName = "login.html"
}

func (c *LoginController) Login() {

	login := c.GetString("login")
	pass := c.GetString("pass")

	var admin models.Admin

	err := database.DB.Where("login = ?", login).First(&admin).Error
	if err != nil {
		c.Data["Error"] = "Login xato"
		c.TplName = "login.html"
		return
	}

	if pass != admin.Password {
		c.Data["Error"] = "Parol xato"
		c.TplName = "login.html"
		return
	}

	c.Ctx.SetCookie("admin", "OK")

	c.Redirect("/admin", 302)
}
