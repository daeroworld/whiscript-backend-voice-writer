package configuration

import "github.com/daeroworld/shared/configuration"

type Variable struct {
	Database *configuration.Database
	Api      *configuration.Api
	Frontend *configuration.Api
}

func NewVariable() *Variable {
	sharedVariable := configuration.NewVariable()
	return &Variable{
		Database: &configuration.Database{
			Uri:      "{DATABASE_IP}",
			Port:     "{DATABASE_PORT}",
			Username: "root",
			Password: "root",
		},
		Api: &configuration.Api{
			Port: sharedVariable.VoiceWriterApi.Port,
		},
		Frontend: &configuration.Api{
			Ip:   "localhost",
			Port: sharedVariable.Frontend.Port,
		},
	}
}
