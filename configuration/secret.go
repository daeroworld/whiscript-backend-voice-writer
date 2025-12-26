package configuration

import "github.com/daeroworld/shared/configuration"

type AwsConfig struct {
	AccessKey       string
	SecretAccessKey string
	BucketName      string
}

type Variable struct {
	Database  *configuration.Database
	Api       *configuration.Api
	Frontend  *configuration.Api
	AwsConfig *AwsConfig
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
		AwsConfig: &AwsConfig{
			AccessKey:       "{AWS_ACCESS_KEY}",
			SecretAccessKey: "{AWS_SECRET_ACCESS_KEY}",
			BucketName:      "{BUCKET_NAME}",
		},
	}
}
