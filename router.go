package main // попробу
import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Router struct {
	r       *chi.Mux
	handler *Handler //пердаем в ройтер Хандлер чтоб можно было обращаться к его функциям
}

func initRouter(h *Handler) *Router { //
	router := &Router{handler: h, r: chi.NewRouter()}

	router.r.Route("/kv", func(r chi.Router) { //настраиваем чи роутер
		router.r.Use(middleware.Logger)    //работает до запроса
		router.r.Use(middleware.Recoverer) //поймает в себя панику и логнет ее
		router.r.Get("/{key}", h.getValue)
		router.r.Post("/{key}", h.setValue)
		router.r.Delete("/{key}", h.deleteValue)
	})
	return router //но теперь это экземпляр структуры в которую мы упаковали роутер
}

func (n *Router) ListenAndServe(addr string) error { //метод который запустит приложение
	fmt.Println("Listening on " + addr)
	if err := http.ListenAndServe(addr, n.r); err != nil {
		return err
	}
	return nil
}
