package config

import (
	"flag"
)

const Templates = "./templates/docx/"

// App provides the application configuration
type App struct {
	Addr         string
	TemplatesDir string
}

func (a App) MustLoad() App {
	addr := flag.String("addr", ":8080", "address to listen on")
	flag.Parse()
	a.Addr = *addr
	return App{
		Addr:         a.Addr,
		TemplatesDir: Templates,
	}
}
