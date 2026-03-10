package server

import (
	"github.com/gofiber/fiber/v2"

	"go-blog/internal/database"
	"go-blog/internal/handler"
	"go-blog/internal/repository"
	"go-blog/internal/service"
)

type FiberServer struct {
	*fiber.App

	dbStatus        map[string]string
	userHandler     handler.UserHandler
	authHandler     handler.AuthHandler
	postHandler     handler.PostHandler
	categoryHandler handler.CategoryHandler
	fileHandler     handler.FileHandler

	authService service.AuthService
}

func New() *FiberServer {
	var db = database.New()

	var userRepository = repository.NewUserRepository(db.GetInstance())
	var postRepository = repository.NewPostRepository(db.GetInstance())
	var categoryRepository = repository.NewCategoryRepository(db.GetInstance())

	var authService = service.NewAuthService(userRepository)
	var fileService = service.NewFileService()

	server := &FiberServer{
		App: fiber.New(fiber.Config{
			ServerHeader: "go-blog",
			AppName:      "go-blog",
		}),
		dbStatus:        db.Health(),
		userHandler:     handler.NewUserHandler(userRepository),
		authHandler:     handler.NewAuthHandler(authService),
		postHandler:     handler.NewPostHandler(postRepository),
		categoryHandler: handler.NewCategoryHandler(categoryRepository),
		fileHandler:     handler.NewFileHandler(fileService),
		authService:     authService,
	}

	return server
}
