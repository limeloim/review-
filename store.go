package main

type Store struct {
	data map[string]string //мапа ссылочный тип
}

func initStore() *Store {
	return &Store{ //cсылка на элемент стпруктуры Где-нибудь в мейне будет store1 := initStore()
		data: make(map[string]string)} //создали пустую мапу как
}

func (s *Store) GetValue(key string) string {
	return s.data[key]
}

func (s *Store) PostValue(key string, value string) { //получет все создает
	s.data[key] = value
}

func (s *Store) Delete(key string) {
	delete(s.data, key)
}
