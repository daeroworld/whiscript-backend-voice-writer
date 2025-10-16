package model

type GenerateCommand struct {
	ProjectName string `form:"projectName"`
	KeyNumber   uint   `form:"keyNumber"`
}
