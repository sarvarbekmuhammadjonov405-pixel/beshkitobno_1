package main

import (
	"beshkitob_no1/database"
	_ "beshkitob_no1/routers"
	"github.com/beego/beego/v2/server/web"
)

func main() {

	database.SQLite()

	web.Run()
}
