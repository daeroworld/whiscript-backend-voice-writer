package configuration

import (
	"fmt"
	"net/http"
	"voice/writer/internal/api/application/controller"
	"voice/writer/internal/api/application/handler"
	"voice/writer/internal/api/domain/service"
	"voice/writer/internal/api/infrastructure/repository/postgresql"
	"voice/writer/internal/model"

	"github.com/daeroworld/shared/database"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type MonoContainer struct {
	Router            *gin.Engine
	Variable          *Variable
	PostgresqlWrapper *database.PostgresqlWrapper
	Handler           handler.IHandler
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
	err := c.PostgresqlWrapper.Driver.AutoMigrate(&model.File{})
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
	panic("not implemented")
}

func (c *MonoContainer) InitDependency(db interface{}) error {

	repo := postgresql.NewRepository(c.PostgresqlWrapper)
	svc := service.NewService(repo)
	c.ctrl = controller.NewController(svc)
	c.Handler = handler.NewHttpHandler(c.ctrl)
	return nil
}

func NewMonoContainer() *MonoContainer {
	ctnr := &MonoContainer{}
	ctnr.InitVariable()
	ctnr.DefineDatabase(nil)
	ctnr.InitDependency(ctnr.PostgresqlWrapper)
	return ctnr
}
