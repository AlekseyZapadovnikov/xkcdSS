package view

import (
	"embed"
	"io/fs"
)

//go:embed static/*
var files embed.FS

// PublicStatic возвращает встроенные публичные статические файлы frontend.
func PublicStatic() (fs.FS, error) {
	return fs.Sub(files, "static/public")
}

// AdminStatic возвращает встроенные статические файлы админской страницы.
func AdminStatic() (fs.FS, error) {
	return fs.Sub(files, "static/admin")
}
