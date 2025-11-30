package main

import (
	"Rakamin_Mini_Project/internal/config"
	"Rakamin_Mini_Project/internal/entity"
	"Rakamin_Mini_Project/internal/handler"
	"Rakamin_Mini_Project/internal/middleware"
	"Rakamin_Mini_Project/internal/repository"
	"Rakamin_Mini_Project/internal/usecase"
	"Rakamin_Mini_Project/pkg/database"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	// Load Config
	cfg := config.LoadConfig()

	// Connect Database
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPass, cfg.DBHost, cfg.DBPort, cfg.DBName)
	database.ConnectDB(dsn)

	// Auto Migrate
	err := database.DB.AutoMigrate(
		&entity.User{},
		&entity.Store{},
		&entity.Address{},
		&entity.Category{},
		&entity.Product{},
		&entity.Transaction{},
		&entity.TransactionDetail{},
		&entity.ProductLog{},
		&entity.ProductPhoto{},
	)
	if err != nil {
		log.Fatal("Failed to migrate database: ", err)
	}
	log.Println("Database migration completed successfully")

	// Init Fiber
	app := fiber.New()

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New())

	// Repositories
	userRepo := repository.NewUserRepository(database.DB)
	addressRepo := repository.NewAddressRepository(database.DB)
	categoryRepo := repository.NewCategoryRepository(database.DB)
	productRepo := repository.NewProductRepository(database.DB)
	storeRepo := repository.NewStoreRepository(database.DB)
	transactionRepo := repository.NewTransactionRepository(database.DB)

	// Usecases
	userUsecase := usecase.NewUserUsecase(userRepo)
	addressUsecase := usecase.NewAddressUsecase(addressRepo)
	categoryUsecase := usecase.NewCategoryUsecase(categoryRepo)
	productUsecase := usecase.NewProductUsecase(productRepo, userRepo)
	storeUsecase := usecase.NewStoreUsecase(storeRepo)
	transactionUsecase := usecase.NewTransactionUsecase(transactionRepo, productRepo, addressRepo, storeRepo, categoryRepo)

	// Handlers
	userHandler := handler.NewUserHandler(userUsecase)
	addressHandler := handler.NewAddressHandler(addressUsecase)
	categoryHandler := handler.NewCategoryHandler(categoryUsecase)
	productHandler := handler.NewProductHandler(productUsecase)
	storeHandler := handler.NewStoreHandler(storeUsecase)
	transactionHandler := handler.NewTransactionHandler(transactionUsecase)

	// Routes
	api := app.Group("/api/v1")
	auth := api.Group("/auth")
	auth.Post("/register", userHandler.Register)
	auth.Post("/login", userHandler.Login)
	app.Static("/uploads", "./uploads")

	// Protected Routes
	api.Get("/user", middleware.AuthMiddleware, userHandler.GetProfile)
	api.Put("/user", middleware.AuthMiddleware, userHandler.UpdateProfile)

	addresses := api.Group("/user/alamat", middleware.AuthMiddleware)
	addresses.Post("/", addressHandler.Create)
	addresses.Get("/", addressHandler.FindAll)
	addresses.Get("/:id", addressHandler.FindByID)
	addresses.Put("/:id", addressHandler.Update)
	addresses.Delete("/:id", addressHandler.Delete)

	categories := api.Group("/category", middleware.AuthMiddleware, middleware.AdminMiddleware)
	categories.Post("/", categoryHandler.Create)
	categories.Get("/", categoryHandler.FindAll)
	categories.Get("/:id", categoryHandler.FindByID)
	categories.Put("/:id", categoryHandler.Update)
	categories.Delete("/:id", categoryHandler.Delete)

	products := api.Group("/product")
	products.Get("/", productHandler.FindAll)
	products.Get("/:id", productHandler.FindByID)

	productsProtected := api.Group("/product", middleware.AuthMiddleware)
	productsProtected.Post("/", productHandler.Create)
	productsProtected.Put("/:id", productHandler.Update)
	productsProtected.Delete("/:id", productHandler.Delete)

	stores := api.Group("/toko", middleware.AuthMiddleware)
	stores.Get("/", storeHandler.FindAll)
	stores.Get("/my", storeHandler.GetMyStore)
	stores.Get("/:id", storeHandler.FindByID)
	stores.Put("/:id", storeHandler.Update) // Postman uses /toko/1 for update? Or /toko/my? User log says PUT /api/v1/toko/1. Let's assume ID is passed but ignored or verified.
	// Actually, StoreHandler.Update uses userID from token, so ID in param might be redundant but if Postman sends it, we should handle the route.
	// Let's map PUT /:id to Update.

	transactions := api.Group("/trx", middleware.AuthMiddleware)
	transactions.Post("/", transactionHandler.Create)
	transactions.Get("/", transactionHandler.FindAll)
	transactions.Get("/:id", transactionHandler.FindByID)

	// Region Routes
	regionUsecase := usecase.NewRegionUsecase()
	regionHandler := handler.NewRegionHandler(regionUsecase)
	provCity := api.Group("/provcity")
	provCity.Get("/listprovincies", regionHandler.GetProvinces)
	provCity.Get("/listcities/:province_id", regionHandler.GetCities)
	provCity.Get("/detailprovince/:province_id", regionHandler.GetProvinceDetail)
	provCity.Get("/detailcity/:city_id", regionHandler.GetCityDetail)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, Rakamin Mini Project!")
	})

	// Start Server
	log.Fatal(app.Listen(":" + cfg.Port))
}
