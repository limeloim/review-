package main //тут попробую работать с мапой
import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"io"
	"net/http"
)

type Handler struct {
	s *Store //Передаем ссылку на тип Сторе
}

func initHandler(store *Store) *Handler {
	return &Handler{s: store}
}

func (h *Handler) getValue(w http.ResponseWriter, r *http.Request) {
	//нужно пролучить ключь из запроса
	key := chi.URLParam(r, "key")

	value := h.s.GetValue(key) // передали ключь
	//if err != nil {

	w.Header().Set("Content-Type", "application/json") //настраиваем ответ в виде json формата
	w.WriteHeader(http.StatusCreated)
	err := json.NewEncoder(w).Encode(value)
	if err != nil {
		http.Error(w, "ошибка", http.StatusBadRequest)
		return
	}
}

func (h *Handler) setValue(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	//value надо получить из тела запроса а не из Адресная строка (URL) curl -X POST "http://localhost:8080/kv/my_key" -d "привет мир"
	bodyBytes, err := io.ReadAll(r.Body) // Спизжено
	if err != nil {
		http.Error(w, "ошибка чтения тела запроса", http.StatusBadRequest)
		return
	}

	value := string(bodyBytes)
	h.s.PostValue(key, value)
	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) deleteValue(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	h.s.Delete(key)
	w.WriteHeader(http.StatusOK)
}
