package main

import (
	"context"
	"fmt"
	"net/http"
)

// Это main тут база приложения
type App struct {
	router http.Handler `json:"router,omitempty"` //роутер который мы через структуру App передаем методам структуры
}

func NewApp() *App { //тут настраивается роутер
	store := initStore()
	handler := initHandler(store)
	routes := initRouter(handler)
	app := &App{
		router: routes.loadRoutes(),
	}
	return app
}

func (a App) Start(ctx context.Context) error {
	server := http.Server{
		Addr:    ":8080",
		Handler: a.router, // передали настроенный роутер через структуру App
	}

	err := server.ListenAndServe()
	if err != nil {
		err := fmt.Errorf("error server start: %w", err) //w спецификатор для формата error
		return err
	}

	return nil
}
