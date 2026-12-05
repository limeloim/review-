package main

import "errors"

var ErrNotFound error = errors.New("not found")

type Store struct {
	data map[string]string //мапа ссылочный тип
}

func initStore() *Store {
	return &Store{ //cсылка на элемент стпруктуры Где-нибудь в мейне будет store1 := initStore()
		data: make(map[string]string)} //создали пустую мапу как
}

func (s *Store) GetValue(key string) (string, error) {
	if _, ok := s.data[key]; ok {
		return s.data[key], nil
	}
	return "", ErrNotFound
}

func (s *Store) PostValue(key string, value string) { //получет все создает
	s.data[key] = value
}

func (s *Store) Delete(key string) error {
	if _, ok := s.data[key]; ok {
		delete(s.data, key)
		return nil // ключ найден и удалён
	}
	return ErrNotFound
}
