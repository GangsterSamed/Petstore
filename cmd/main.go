package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	httpSwagger "github.com/swaggo/http-swagger"
	"log"
	"net/http"
	"os"
	"os/signal"
	_ "studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/Petstore/docs"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/Petstore/internal/controller"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/Petstore/internal/repository"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/Petstore/internal/service"
	"syscall"
	"time"
)

func tokenMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expectedToken := os.Getenv("FIXED_TOKEN")

		token := r.Header.Get("api_key")
		if token == "" {
			http.Error(w, "Missing token", http.StatusUnauthorized)
			return
		}
		if token != expectedToken {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// @title           PetStore API
// @version         1.0
// @description     API для управления зоомагазином. Некоторые методы требуют JWT-токен.
// @tag.name       pet
// @tag.description Everything about your Pets
// @tag.x-order 1
// @tag.name       store
// @tag.description Access to Petstore orders
// @tag.x-order 2
// @tag.name       user
// @tag.description Operations about user
// @tag.x-order 3
// @termsOfService  http://swagger.io/terms/
// @contact.name   API Support
// @contact.email  support@example.com
// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT
// @host      localhost:8080
// @BasePath  /
// @securityDefinitions.apikey  ApiKeyAuth
// @in                          header
// @name                        api_key
func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Ошибка при загрузке .env файла")
	}

	// Чтение переменных из .env
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")

	// Формируем строку подключения
	connStr := fmt.Sprintf("user=%s password=%s dbname=%s host=%s port=%s sslmode=disable", dbUser, dbPassword, dbName, dbHost, dbPort)

	// Подключаемся к базе данных
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Ошибка при подключении к базе данных:", err)
	}
	defer db.Close()

	// Проверка подключения
	err = db.Ping()
	if err != nil {
		log.Fatal("Ошибка при проверке подключения:", err)
	} else {
		fmt.Println("Успешное подключение к базе данных!")
	}

	// Проверка наличия таблиц
	tables := []string{"pets", "store", "users"}
	for _, table := range tables {
		if _, err := db.ExecContext(context.Background(),
			`SELECT 1 FROM information_schema.tables WHERE table_name = $1 LIMIT 1`,
			table); err != nil {
			log.Fatalf("Ошибка при проверке таблицы %s: %v", table, err)
		}
	}

	// Создаём реализацию интерфейсов
	var userRepo repository.UserRepository = repository.NewPostgresUserRepository(db)
	var petRepo repository.PetRepository = repository.NewPostgresPetRepository(db)
	var storeRepo repository.PetStoreRepository = repository.NewStoreRepoPG(db)

	userService := service.NewUserService(userRepo)
	petService := service.NewPetService(petRepo)
	storeService := service.NewPetStore(storeRepo)

	// Инициализация контроллеров
	resp := controller.JSONResponder{}
	userController := controller.NewUserController(resp, userService)
	petController := controller.NewPetController(resp, petService)
	storeController := controller.NewPetStoreController(resp, storeService)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	r.Group(func(r chi.Router) {
		r.Use(tokenMiddleware) // Все маршруты внутри будут требовать токен
		r.Route("/pet", func(r chi.Router) {
			r.Post("/{petId}/uploadImage", petController.UploadImage)
			r.Post("/", petController.CreatePet)
			r.Put("/", petController.UpdatePet)
			r.Get("/findByStatus", petController.GetPetByStatus)
			r.Get("/{petId}", petController.GetPetByID)
			r.Post("/{petId}", petController.UpdatePetWithFormData)
			r.Delete("/{petId}", petController.DeletePet)
		})
	})

	r.Route("/store", func(r chi.Router) {
		// Защищенный метод с токеном:
		r.Group(func(r chi.Router) {
			r.Use(tokenMiddleware)
			r.Get("/inventory", storeController.GetPetInventoryByStatus)
		})
		// Остальные методы магазина доступны без токена:
		r.Post("/order", storeController.CreateOrder)
		r.Get("/order/{orderId}", storeController.GetOrderByID)
		r.Delete("/order/{orderId}", storeController.DeleteOrderByID)
	})

	r.Route("/user", func(r chi.Router) {
		r.Post("/createWithList", userController.CreateUsersWithList)
		r.Get("/{username}", userController.GetUserByUsername)
		r.Put("/{username}", userController.UpdateUser)
		r.Delete("/{username}", userController.DeleteUser)
		r.Get("/login", userController.Login)
		r.Get("/logout", userController.LogoutUser)
		r.Post("/createWithArray", userController.CreateUsersWithArray)
		r.Post("/", userController.CreateUser)
	})

	// Создание HTTP-сервера
	server := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Создание канала для получения сигналов остановки
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		// Запуск сервера
		log.Println("Server running on :8080")
		if err = server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	// Ожидание сигнала остановки
	<-stop
	log.Println("Received shutdown signal, shutting down...")
	// Создание контекста с таймаутом для graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// Остановка сервера с использованием graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Error during shutdown: %v", err)
	}

	log.Println("Server stopped gracefully")
}
