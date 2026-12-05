package main //тут попробую работать с мапой
import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	store *Store //Передаем ссылку на тип Сторе
}

func initHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) getValue(w http.ResponseWriter, r *http.Request) {
	//нужно пролучить ключь из запроса
	key := chi.URLParam(r, "key") //нет пустой ключ не задумывался
	if key == "" {
		http.Error(w, "key is empty", http.StatusBadRequest)
		return
	}

	value, err := h.store.GetValue(key) // передали ключь
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(w, "значение не найдено", http.StatusNotFound)
			return
		}
		http.Error(w, "ошибка сервера", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json") //настраиваем ответ в виде json формата
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(value)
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
	h.store.PostValue(key, value)
	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) deleteValue(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	if err := h.store.Delete(key); err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(w, "значение не найдено", http.StatusNotFound)
			return
		}
		http.Error(w, "ошибка сервера", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
