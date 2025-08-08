package web

import (
	"context"
	"log"
	"strconv"

	"golang-link-shorten/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func StartWebServer(port int, urlService *service.UrlService) {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	// Serve static files
	app.Static("/", "./web/static")

	// Redirect route for short URLs
	app.Get("/:shortCode", func(c *fiber.Ctx) error {
		shortCode := c.Params("shortCode")

		// Skip if it's a static file request
		if shortCode == "favicon.ico" || shortCode == "css" || shortCode == "js" {
			return c.Next()
		}

		result, err := urlService.AccessURL(context.Background(), shortCode)
		if err != nil {
			return c.Status(404).SendFile("./web/static/404.html")
		}

		return c.Redirect(result.URL, 302)
	})

	// API routes for frontend
	api := app.Group("/api")

	api.Post("/shorten", func(c *fiber.Ctx) error {
		var req struct {
			URL string `json:"url"`
		}

		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		result, err := urlService.CreateShortURL(context.Background(), req.URL)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.JSON(result)
	})

	api.Get("/shorten/:shortCode", func(c *fiber.Ctx) error {
		shortCode := c.Params("shortCode")

		result, err := urlService.GetOriginalURL(context.Background(), shortCode)
		if err != nil {
			return c.Status(404).JSON(fiber.Map{
				"error": "URL not found",
			})
		}

		return c.JSON(result)
	})

	api.Get("/shorten/:shortCode/stats", func(c *fiber.Ctx) error {
		shortCode := c.Params("shortCode")

		result, err := urlService.GetURLStats(context.Background(), shortCode)
		if err != nil {
			return c.Status(404).JSON(fiber.Map{
				"error": "URL not found",
			})
		}

		return c.JSON(result)
	})

	api.Put("/shorten/:shortCode", func(c *fiber.Ctx) error {
		shortCode := c.Params("shortCode")

		var req struct {
			URL string `json:"url"`
		}

		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}

		result, err := urlService.UpdateURL(context.Background(), shortCode, req.URL)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.JSON(result)
	})

	api.Delete("/shorten/:shortCode", func(c *fiber.Ctx) error {
		shortCode := c.Params("shortCode")

		err := urlService.DeleteURL(context.Background(), shortCode)
		if err != nil {
			return c.Status(404).JSON(fiber.Map{
				"error": "URL not found",
			})
		}

		return c.SendStatus(204)
	})

	log.Printf("Starting web server on port %d...", port)
	log.Fatal(app.Listen(":" + strconv.Itoa(port)))
}
