package configuration

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"voice/writer/internal/api/application/controller"
	"voice/writer/internal/api/application/handler"
	"voice/writer/internal/api/domain/service"
	"voice/writer/internal/api/domain/service/aws"
	"voice/writer/internal/api/infrastructure/repository/postgresql"
	"voice/writer/internal/api/infrastructure/s3"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	sharedModel "github.com/daeroworld/shared/model"

	"github.com/daeroworld/shared/database"

	pb "github.com/daeroworld/shared/proto/voice"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

type MonoContainer struct {
	Router            *gin.Engine
	Variable          *Variable
	PostgresqlWrapper *database.PostgresqlWrapper
	Handler           handler.IHandler
	GRPCHandler       *handler.GRPCHandler
	ctrl              controller.IController
}

func (c *MonoContainer) GetHttpHandler() http.Handler {
	return c.Router.Handler()
}

func (c *MonoContainer) InitVariable() error {
	c.Variable = NewVariable()
	return nil
}

func (c *MonoContainer) SetRouter(router any) {
	c.Router = router.(*gin.Engine)

	front := fmt.Sprintf("http://%s:%d", c.Variable.Frontend.Ip, c.Variable.Frontend.Port)
	c.Router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{front}, // Allow frontend domain
		AllowMethods:     []string{"GET", "POST", "OPTIONS", "PATCH", "DELETE"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))
}

func (c *MonoContainer) DefineDatabase(databaseWrappers ...any) error {
	c.PostgresqlWrapper = database.ConnectPostgresqlDatabase(c.Variable.Database)
	//ctnrMysqlWrapper := databaseWrappers[0].(*database.MysqlWrapper)
	err := c.PostgresqlWrapper.Driver.AutoMigrate(&sharedModel.File{}, &sharedModel.Chunk{})
	if err != nil {
		return err
	}
	//c.MysqlWrapper = ctnrMysqlWrapper
	return nil
}

func (c *MonoContainer) DefineRoute(router interface{}) error {
	ginRouter, ok := router.(*gin.Engine)
	if !ok {
		ginRouter = gin.Default()
	}
	c.Router = ginRouter
	voiceGroup := c.Router.Group("/api/v1/voice")
	{

		voiceGroup.POST("", c.Handler.Generate)

	}
	return nil
}

func (c *MonoContainer) DefineGrpc() error {
	lis, err := net.Listen("tcp", fmt.Sprintf("%s:%d", c.Variable.Api.Ip, c.Variable.Api.Port))
	if err != nil {
		return fmt.Errorf("failed to listen : %d, %w", c.Variable.Api.Port, err)
	}
	server := grpc.NewServer()
	pb.RegisterVoiceWriterServer(server, c.GRPCHandler)
	go func() {
		if servErr := server.Serve(lis); servErr != nil {
			return
		}
	}()
	return nil
}

func (c *MonoContainer) InitDependency(db interface{}) error {

	fileRepo := postgresql.NewFileRepository(c.PostgresqlWrapper)
	chunkRepo := postgresql.NewChunkRepository(c.PostgresqlWrapper)

	cfg, _ := config.LoadDefaultConfig(
		context.TODO(),
		config.WithRegion("ap-northeast-2"),
		config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(
				c.Variable.AwsConfig.AccessKey,
				c.Variable.AwsConfig.SecretAccessKey,
				"",
			),
		),
	)

	presigner := s3.NewPresigner(cfg, c.Variable.AwsConfig.BucketName)
	s3 := s3.NewS3(cfg, c.Variable.AwsConfig.BucketName)

	svc := service.NewService(fileRepo, chunkRepo)
	awsSvc := aws.NewAwsService(presigner, s3)
	c.ctrl = controller.NewController(svc, awsSvc)
	c.Handler = handler.NewHttpHandler(c.ctrl)
	return nil
}

func NewMonoContainer() *MonoContainer {
	ctnr := &MonoContainer{}
	ctnr.InitVariable()
	ctnr.DefineDatabase(nil)
	ctnr.InitDependency(ctnr.PostgresqlWrapper)
	ctnr.DefineGrpc()
	return ctnr
}
