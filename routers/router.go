package routers

import (
	"beshkitob_no1/controllers"
	"github.com/beego/beego/v2/server/web"
)

func init() {

	web.Router("/", &controllers.HomeController{}, "get:Index")

	web.Router("/exit", &controllers.LogoutController{}, "get:ExitApp")

	web.Router("/admin", &controllers.AdminController{}, "get:Index")

	web.Router("/books", &controllers.BookController{}, "get:Index")

	web.Router("/book/add", &controllers.BookController{}, "get:Add")
	web.Router("/book/add", &controllers.BookController{}, "post:AddBookData")

	web.Router("/book/:id/delete", &controllers.BookController{}, "get:Delete")
	web.Router("/book/:id/view", &controllers.BookController{}, "get:Show")
	web.Router("/book/:id/edit", &controllers.BookController{}, "get:Edit")
	web.Router("/book/:id/update", &controllers.BookController{}, "post:Update")

	web.Router("/login", &controllers.LoginController{}, "get:Index;post:Login")

}
