package explorer

import "github.com/kailashchoudhary11/cogniql/internal/models"

type Model struct {
	conn models.DBDetails
}

func New() Model {
	return Model{}
}
