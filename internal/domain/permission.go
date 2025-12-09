package domain

type Permission struct{
	ID string `json:"id" db:"id"`
	Key string `json:"key" db:"key"`
	Module string `json:"module" db:"module"`
	Description string `json:"description" db:"description"`
}

