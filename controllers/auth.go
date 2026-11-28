package controllers

import (
	"os"
	"strconv"
	"time"

	"go_auth/database"
	"go_auth/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)


func Register(c *fiber.Ctx) error {
	var data map[string]string



	if err := c.BodyParser(&data); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message" : "Invalid request",
		})
	}

	if data["name"] == "" || data["email"] == "" || data["password"] == "" {
		return c.Status(400).JSON(fiber.Map{
			"message" : "name, email and password are required",
		})
	}

	// Hash the password
	password, err := bcrypt.GenerateFromPassword([]byte(data["password"]), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"message": "Could not hash password",
		})
	}

	//Create the user
	user := models.User {
		Name:  data["name"],
		Email: data["email"],
		Password: password,
	}

	// save it in the database
	result := database.DB.Create(&user)
	if result.Error != nil {
		return c.Status(400).JSON(fiber.Map{
			"message" : "Email already exist",
		})
	}

	// send the user back 
	return c.JSON(user)
}

func Login(c *fiber.Ctx) error {
	// 1. Read the data sent by the client
	var data map[string]string

	if err := c.BodyParser(&data); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Invalid request",
		})
	}

	// 2. Find the user by email
	var user models.User
	database.DB.Where("email = ?", data["email"]).First(&user)

	// If no user was found, the Id stays 0
	if user.Id == 0 {
		return c.Status(400).JSON(fiber.Map{
			"message": "Invalid email or password",
		})
	}

	// 3. Compare the typed password with the stored hash
	err := bcrypt.CompareHashAndPassword(user.Password, []byte(data["password"]))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Invalid email or password",
		})
	}

	// 4. Create the JWT
	claims := jwt.RegisteredClaims{
		Issuer:    strconv.Itoa(int(user.Id)),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"message": "Could not create token",
		})
	}

	// 5. Put the token in a cookie
	cookie := fiber.Cookie{
		Name:     "jwt",
		Value:    signedToken,
		Expires:  time.Now().Add(24 * time.Hour),
		HTTPOnly: true,
	}
	c.Cookie(&cookie)

	return c.JSON(fiber.Map{
		"message": "Login successful",
	})
}

func User(c *fiber.Ctx) error {

	// read teh cookie 
	cookie := c.Cookies("jwt")

	token, err := jwt.ParseWithClaims(cookie, &jwt.RegisteredClaims{}, func(t *jwt.Token) (interface{}, error) {
		return []byte(os.Getenv("JWT_SECRET")), nil
	})

	if err != nil || !token.Valid {
		return c.Status(401).JSON(fiber.Map{
			"message" : "Unauthenticated",
		})
	}

	// ge t the user id from the token 
	claims := token.Claims.(*jwt.RegisteredClaims)

	// find the user in the database
	var user models.User
	database.DB.Where("id = ?", claims.Issuer).First(&user)

	if user.Id == 0 {
		return c.Status(401).JSON(fiber.Map{
			"message" : "Unauthenticated",
		})
	}

	return c.JSON(user)

}


func Logout(c *fiber.Ctx) error {
	cookie := fiber.Cookie{
		Name:     "jwt",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour),
		HTTPOnly: true,
	}
	c.Cookie(&cookie)

	return c.JSON(fiber.Map{
		"message": "Logout successful",
	})
}