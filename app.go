package main

import (
	"context"
	"fmt"
)

// Это main тут база приложения
type App struct {
	r *Router //теперь тут лежит ссылка на структуру роутер содержущую сам чи сакс роутер тоесть его обертку
}

func NewApp() *App { //тут настраивается роутер
	store := initStore()
	handler := initHandler(store)

	router := initRouter(handler) //

	app := &App{
		//router: routes.loadRoutes(), // я создаю обьект структуры rotes чтобы просто через него  тут вызвать метод один раз КАк подругому
		r: router, //возвращает *Router, а не *chi.Mux
	}
	return app
}

func (a App) Start(ctx context.Context) error {

	/*
		router := NewRouterNotifications(handler)

		err = router.Route(":8080")
		if err != nil {
			fmt.Println(err)
		}

	*/

	err := a.r.ListenAndServe(":8080") //запускаем приложение
	if err != nil {
		fmt.Println(err)
	}
	/*
		server := http.Server{
			Addr:    ":8080",
			Handler: a.router, // передали настроенный роутер через структуру App
		}

		err := server.ListenAndServe()
		if err != nil {
			err := fmt.Errorf("error server start: %w", err) //w спецификатор для формата error
			return err
		}

	*/

	return nil
}
