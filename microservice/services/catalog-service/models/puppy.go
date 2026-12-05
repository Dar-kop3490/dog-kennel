package models

// Puppy — публичная модель (по OpenAPI)
type Puppy struct {
	ID        string  `json:"id"`
	Breed     string  `json:"breed"`
	LitterID  string  `json:"litterId"`
	BirthDate string  `json:"birthDate,omitempty"`
	Gender    string  `json:"gender,omitempty"`
	Status    string  `json:"status"`
	Price     float64 `json:"price"`
	PhotoURL  string  `json:"photoUrl,omitempty"`
}

// PuppyInternal — внутренняя модель (только id, status, price)
type PuppyInternal struct {
	ID     string  `json:"id"`
	Status string  `json:"status"`
	Price  float64 `json:"price"`
}

// PuppyPage — страница результатов
type PuppyPage struct {
	Content       []Puppy `json:"content"`
	Page          int     `json:"page"`
	Size          int     `json:"size"`
	TotalElements int     `json:"totalElements"`
	TotalPages    int     `json:"totalPages"`
}