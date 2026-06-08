package main

import (
	"bmstu_diplom/internal/logic/controllers"
	"bmstu_diplom/internal/logic/models"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

var drinks []models.Drink
var ratings []models.Rating
var users []models.User

const N = 5
const sessionName = "user-session"
const secretKey = "your-secret-key"

func main() {
	readDrinks, err := controllers.ReadDrinks("deployments/data/drinks.csv")
	if err != nil {
		log.Fatal(err)
	}
	drinks = append(drinks, readDrinks...)

	readRatings, err := controllers.ReadRatings("deployments/data/ratings.csv")
	if err != nil {
		log.Fatal(err)
	}
	ratings = append(ratings, readRatings...)

	readUsers, err := controllers.ReadUsers("deployments/data/users.csv")
	if err != nil {
		log.Fatal(err)
	}
	users = append(users, readUsers...)

	// Создаем роутер
	r := gin.Default()

	// Используем cookie-based сессии
	store := cookie.NewStore([]byte(secretKey))
	r.Use(sessions.Sessions(sessionName, store))

	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")

	// Маршруты
	r.GET("/", showIndexPage)
	r.GET("/drink/:id", showDrinkPage)
	r.POST("/drink/:id/rate", rateDrink)
	r.GET("/login", showLoginPage)
	r.POST("/login", performLogin)

	r.GET("/admin", showAdminPage)
	r.GET("/admin/add-drink-page", showAddDrinkPage) // Новый маршрут для страницы добавления напитка
	r.POST("/admin/add-drink", addDrink)
	r.POST("/admin/delete-drink/:id", deleteDrink)

	r.GET("/register", showRegisterPage)
	r.POST("/register", performRegister)

	// Группа маршрутов, защищенных аутентификацией
	auth := r.Group("/auth")
	auth.Use(authMiddleware())
	{
		auth.GET("/profile", showProfilePage)
		auth.GET("/logout", logout)
	}

	// Запуск сервера
	r.Run(":8080")
}

// Middleware для проверки аутентификации пользователя
func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		user := session.Get("user")
		if user == nil {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}
		c.Next()
	}
}

func showIndexPage(c *gin.Context) {
	user, _ := c.Cookie("user")

	for _, drink := range drinks {
		fmt.Println("drink:", drink.Name)
	}
	c.HTML(http.StatusOK, "index.html", gin.H{
		"drinks": drinks,
		"user":   user,
	})
}

func showDrinkPage(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var selectedDrink models.Drink
	for _, drink := range drinks {
		if drink.ID == id {
			selectedDrink = drink
			break
		}
	}

	pivotTable, err := controllers.CreatePivotTable(ratings)
	if err != nil {
		log.Fatal(err)
	}

	similarities := controllers.BuildSimilarityMatrix(pivotTable)

	recommendationID := controllers.RecommendDrinks(selectedDrink.ID, similarities, drinks, N)
	var recommendedDrinks []models.Drink
	for _, drinkID := range recommendationID {
		for _, drink := range drinks {
			if drink.ID == drinkID {
				recommendedDrinks = append(recommendedDrinks, drink)
			}
		}
	}

	user, _ := c.Cookie("user")
	c.HTML(http.StatusOK, "drink.html", gin.H{
		"drink":             selectedDrink,
		"recommendedDrinks": recommendedDrinks,
		"user":              user,
	})
}

func showLoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}

func performLogin(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	if username == "admin" && password == "admin" { // Пример проверки для администратора
		c.SetCookie("user", username, 3600, "/", "localhost", false, true)
		c.Redirect(http.StatusFound, "/admin")
		return
	} else if username != "" && password != "" {
		session := sessions.Default(c)
		session.Set("user", username)
		session.Save()
		if controllers.CheckRegisterUser(username, users) {
			c.SetCookie("user", username, 3600, "/", "localhost", false, true)
			c.Redirect(http.StatusFound, "/")
			return
		}
	}

	c.HTML(http.StatusUnauthorized, "login.html", gin.H{
		"message": "Неверное имя пользователя или пароль",
	})
}

func showRegisterPage(c *gin.Context) {
	c.HTML(http.StatusOK, "register.html", nil)
}

func performRegister(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	// Пусть просто проверкой будет, что имя пользователя и пароль не пустые
	if username != "" && password != "" && username != "admin" && password != "admin" {
		session := sessions.Default(c)
		session.Set("user", username)
		user := models.User{ID: len(users) + 1, Login: username, Password: password}
		session.Save()
		controllers.AddUser("deployments/data/users.csv", user)
		users = append(users, user)
		c.SetCookie("user", username, 3600, "/", "localhost", false, true)
		c.Redirect(http.StatusFound, "/")
		return
	}

	c.HTML(http.StatusUnauthorized, "login.html", gin.H{
		"message": "Неверное имя пользователя или пароль",
	})
}

func showProfilePage(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")
	c.HTML(http.StatusOK, "profile.html", gin.H{
		"user": user,
	})
}

func logout(c *gin.Context) {
	session := sessions.Default(c)
	session.Delete("user")
	session.Save()
	c.SetCookie("user", "", -1, "/", "localhost", false, true)
	c.Redirect(http.StatusFound, "/")
}

func rateDrink(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	//rating, _ := strconv.Atoi(c.PostForm("rating"))
	_, err := c.Cookie("user")

	if err != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"message": "Пожалуйста, войдите, чтобы оценить напиток",
		})
		return
	}

	//ratings = append(ratings, models.Rating{
	//	IDUser:    user,
	//	IDDrink: id,
	//	Rating:  rating,
	//})

	c.Redirect(http.StatusFound, fmt.Sprintf("/drink/%d", id))
}

func showAdminPage(c *gin.Context) {
	user, _ := c.Cookie("user")
	if user != "admin" {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	c.HTML(http.StatusOK, "admin.html", gin.H{
		"drinks": drinks,
		"user":   user,
	})
}

func deleteDrink(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	for i, drink := range drinks {
		if drink.ID == id {
			drinks = append(drinks[:i], drinks[i+1:]...)
			break
		}
	}

	c.Redirect(http.StatusFound, "/admin")
}

func showAddDrinkPage(c *gin.Context) {
	user, _ := c.Cookie("user")
	if user != "admin" {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	c.HTML(http.StatusOK, "add_drink.html", gin.H{
		"user": user,
	})
}

func addDrink(c *gin.Context) {
	name := c.PostForm("name")
	drinkType := c.PostForm("type")
	country := c.PostForm("country")
	count, _ := strconv.Atoi(c.PostForm("count"))
	price, _ := strconv.Atoi(c.PostForm("price"))
	acidity := c.PostForm("acidity")
	abv, _ := strconv.ParseFloat(c.PostForm("abv"), 64)

	// Генерация ID для нового напитка
	newID := len(drinks) + 1

	// Получение загруженного файла изображения
	file, err := c.FormFile("image")
	if err != nil {
		c.String(http.StatusBadRequest, fmt.Sprintf("get form err: %s", err.Error()))
		return
	}

	// Сохранение изображения на сервере с именем, состоящим из ID напитка
	imagePath := fmt.Sprintf("static/images/%d.jpeg", newID)
	if err := c.SaveUploadedFile(file, imagePath); err != nil {
		c.String(http.StatusInternalServerError, fmt.Sprintf("upload file err: %s", err.Error()))
		return
	}

	newDrink := models.Drink{
		ID:      newID,
		Name:    name,
		Type:    drinkType,
		Country: country,
		Count:   count,
		Price:   price,
		Acidity: acidity,
		Abv:     abv,
	}
	drinks = append(drinks, newDrink)

	c.Redirect(http.StatusFound, "/admin")
}
