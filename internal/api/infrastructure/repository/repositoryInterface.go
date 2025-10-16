package repository

import (
	"voice/writer/internal/model"
)

type IRepository interface {
	Save(*model.File) (*model.File, error)
}
