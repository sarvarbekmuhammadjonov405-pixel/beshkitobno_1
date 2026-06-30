package models

import "time"

type Book struct {
	ID     int
	Name   string
	Lang   string
	Year   int16
	Pages  uint16
	ISBN   string
	Author string
	Image  string

	CreatedAt time.Time
}
