package controllers

import (
	"beshkitob_no1/database"
	"beshkitob_no1/models"
	"fmt"
	"github.com/beego/beego/v2/server/web"
)

type BookController struct {
	web.Controller
}

func (c *BookController) Prepare() {

	admin := c.Ctx.GetCookie("admin")
	if admin == "" {
		c.Redirect("/login", 302)
		c.StopRun()
		return
	}

}

func (c *BookController) Index() {

	var books []models.Book
	database.DB.Find(&books)

	c.Data["Books"] = books

	c.TplName = "book.html"
}

func (c *BookController) Add() {
	c.TplName = "add.html"
}

func (c *BookController) AddBookData() {

	var Name = c.GetString("Name")
	var Lang = c.GetString("Lang")
	var Year, _ = c.GetInt16("Year", 0)
	var Pages, _ = c.GetInt16("Pages", 0)
	var ISBN = c.GetString("ISBN")
	var Author = c.GetString("Author")

	// var Image = c.GetFile("Image")

	var book models.Book
	book.Name = Name
	book.Lang = Lang
	book.Year = Year
	book.Pages = uint16(Pages)
	book.ISBN = ISBN
	book.Author = Author

	database.DB.Create(&book)

	c.Redirect("/books", 302)
}

func (c *BookController) Delete() {
	id := c.Ctx.Input.Param(":id")

	var book models.Book

	database.DB.Where("id = ?", id).First(&book)

	database.DB.Delete(&book)

	c.Redirect("/books", 302)
}

func (c *BookController) Show() {

	id := c.Ctx.Input.Param(":id")

	var book models.Book

	database.DB.Where("id = ?", id).First(&book)

	c.Data["Book"] = book

	c.TplName = "book_view.html"
}

func (c *BookController) Edit() {

	id := c.Ctx.Input.Param(":id")

	var book models.Book

	database.DB.Where("id = ?", id).First(&book)

	c.Data["Book"] = book

	c.TplName = "edit_book.html"
}

func (c *BookController) Update() {

	id := c.Ctx.Input.Param(":id")
	var book models.Book
	database.DB.Where("id = ?", id).First(&book)

	var Name = c.GetString("Name")
	var Lang = c.GetString("Lang")
	var Year, _ = c.GetInt16("Year", 0)
	var Pages, _ = c.GetInt16("Pages", 0)
	var ISBN = c.GetString("ISBN")
	var Author = c.GetString("Author")

	book.Name = Name
	book.Lang = Lang
	book.Year = Year
	book.Pages = uint16(Pages)
	book.ISBN = ISBN
	book.Author = Author

	database.DB.Save(&book)

	c.Redirect(fmt.Sprintf("/book/%d/view", book.ID), 302)
}
