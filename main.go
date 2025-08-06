package main

import (
	"encoding/json"
	"time"
  "fmt"
	"github.com/ansrivas/fiberprometheus/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

type Item struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"`
}

var items = []Item{
	{ID: 1, Name: "Apple", Price: 30},
	{ID: 2, Name: "Banana", Price: 20},
}

func main() {
	app := fiber.New()
	app.Use(requestid.New())
	// Setup logger middleware with JSON format to STDOUT
	app.Use(func(c *fiber.Ctx) error {
		start := time.Now()
		
		// Capture request body
		reqBody := string(c.Body())
		
		if err := c.Next(); err != nil {
			return err
		}
		
		ms := time.Since(start).Milliseconds()
		
		// Capture response body
		resBody := string(c.Response().Body())
		
		// JSON escape the bodies
		reqBodyEscaped, _ := json.Marshal(reqBody)
		resBodyEscaped, _ := json.Marshal(resBody)
		
		fmt.Printf(`{"time":"%s","method":"%s","path":"%s","status":%d,"duration_ms":%d,"ip":"%s","req_body":%s,"response_body":%s}`+"\n", 
			time.Now().UTC().Format(time.RFC3339Nano), 
			c.Method(), 
			c.Path(), 
			c.Response().StatusCode(), 
			ms, 
			c.IP(),
			string(reqBodyEscaped),
			string(resBodyEscaped))
		return nil
	})

	// Setup fiberprometheus
	prometheus := fiberprometheus.New("go-fiber-sample-app")
	prometheus.RegisterAt(app, "/metrics")
	app.Use(prometheus.Middleware)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Welcome to the Go Fiber Sample App!")
	})

	app.Get("/items", func(c *fiber.Ctx) error {
		time.Sleep(2 * time.Second)
		return c.JSON(items)
	})

	app.Get("/items/:id", func(c *fiber.Ctx) error {
		id, err := c.ParamsInt("id")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID"})
		}
		for _, item := range items {
			if item.ID == id {
				return c.JSON(item)
			}
		}
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Item not found"})
	})

	app.Post("/items", func(c *fiber.Ctx) error {
		var newItem Item
		if err := c.BodyParser(&newItem); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
		}
		newItem.ID = len(items) + 1
		items = append(items, newItem)
		return c.Status(fiber.StatusCreated).JSON(newItem)
	})

	app.Listen(":3000")
}
