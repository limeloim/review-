package main // попробу
import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Routes struct {
	handler *Handler //пердаем в ройтер Хандлер чтоб можно было обращаться к его функциям
}

func initRouter(r *Handler) *Routes {
	return &Routes{handler: r}
}

func (n *Routes) loadRoutes() *chi.Mux { //«карту» маршрутов
	router := chi.NewRouter()

	router.Route("/kv", func(r chi.Router) {
		r.Use(middleware.Logger)    //работает до запроса
		r.Use(middleware.Recoverer) //поймает в себя панику и логнет ее
		r.Get("/{key}", n.handler.getValue)
		r.Post("/{key}", n.handler.setValue)
		r.Delete("/{key}", n.handler.deleteValue)
	})
	return router
}
