package Repository

import "github.com/google/uuid"

type UserGetOneDTO struct {
	ID    uuid.UUID
	Email string
}
