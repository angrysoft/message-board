package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/extractors"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/gofiber/template/html/v3"
	"golang.org/x/crypto/bcrypt"
)

const loginPath = "/login"
const msgFile = "./msg.txt"

type Users struct {
	Users map[string]string `json:"users"`
}

func handleLogin(users Users) fiber.Handler {
	return func(c fiber.Ctx) error {
		s := session.FromContext(c)
		username := c.FormValue("username")
		password := c.FormValue("password")
		if _, ok := users.Users[username]; ok && bcrypt.CompareHashAndPassword([]byte(users.Users[username]), []byte(password)) == nil {
			if err := s.Regenerate(); err != nil {
				return c.Status(500).SendString("Session error")
			}
			s.Set("user_id", 1)
			s.Set("authenticated", true)
			return c.Redirect().To("/edit")
		}
		return c.Status(401).SendString("Invalid credentials")
	}
}

func handleMsg(c fiber.Ctx) error {
	text := "Brak komunikatów"
	file, err := os.ReadFile(msgFile)
	if err == nil {
		text = string(file)
	}
	return c.SendString(text)
}

func handleLogout(c fiber.Ctx) error {
	s := session.FromContext(c)
	if err := s.Destroy(); err != nil {
		return c.Status(500).SendString("Session error")
	}
	return c.Redirect().To(loginPath)
}

func handleEditGet(c fiber.Ctx) error {
	s := session.FromContext(c)
	if s.Get("authenticated") != true {
		return c.Redirect().To(loginPath)
	}
	text := ""
	file, err := os.ReadFile(msgFile)
	if err == nil {
		text = string(file)
	}
	return c.Render("edit", fiber.Map{"msg": text})
}

func handleEditPost(c fiber.Ctx) error {
	s := session.FromContext(c)
	if s.Get("authenticated") != true {
		return c.Redirect().To(loginPath)
	}
	text := c.FormValue("msg")
	if err := os.WriteFile(msgFile, []byte(text), 0644); err != nil {
		return c.Status(500).Render("status", fiber.Map{"status": "Błąd podczas zapisywania wiadomości"})
	}
	return c.Render("status", fiber.Map{"status": "Wiadomość została zapisana"})
}

func loadUsersFromFile(usersFile string) (Users, error) {
	file, err := os.ReadFile(usersFile)
	if err != nil {
		return Users{}, err
	}
	var users Users
	if err := json.Unmarshal(file, &users); err != nil {
		return Users{}, err
	}
	return users, nil
}

func handleGetWeather(c fiber.Ctx) error {
	url := "https://wttr.in/gdynia?format=1"
	resp, err := http.Get(url)
	if err != nil {
		return c.Status(500).SendString("Error fetching weather")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return c.Status(500).SendString("Error reading weather response")
	}
	return c.SendString(string(body))
}

func main() {
	userFileToLoad := "./users.json"
	if len(os.Args) > 1 {
		userFileToLoad = os.Args[1]
	}
	if _, err := os.Stat(userFileToLoad); os.IsNotExist(err) {
		panic("Users file not found. Please run the gen_password tool to create it.")
	}

	users, err := loadUsersFromFile(userFileToLoad)
	for user, pass := range users.Users {
		println("Loaded user:", user, "with password:", pass)
	}

	if err != nil {
		panic("Failed to load users")
	}
	engine := html.New("./views", ".html")
	engine.Reload(true)

	app := fiber.New(fiber.Config{
		Views: engine,
	})

	app.Use(session.New(session.Config{
		CookieSecure:    true,             // HTTPS only
		CookieHTTPOnly:  true,             // Prevent XSS
		CookieSameSite:  "Lax",            // CSRF protection
		IdleTimeout:     30 * time.Minute, // Session timeout
		AbsoluteTimeout: 24 * time.Hour,   // Maximum session life
		Extractor:       extractors.FromCookie("__Host-session_id"),
	}))

	app.Post(loginPath, handleLogin(users))
	app.Get("/", func(c fiber.Ctx) error {
		return c.Render("index", fiber.Map{})
	})
	app.Get("/msg", handleMsg)
	app.Get(loginPath, func(c fiber.Ctx) error {
		return c.Render("login", fiber.Map{})
	})
	app.Get("/logout", handleLogout)
	app.Get("/edit", handleEditGet)
	app.Get("/weather", handleGetWeather)
	app.Post("/edit", handleEditPost)

	app.Listen(":3000")
}
