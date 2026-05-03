package main

import (
	"log"
	"sync"

	"github.com/gofiber/fiber/v3"
)

func main() {
	type resp struct {
		Status int      `json:"status"`
		Data   struct{} `json:"data"`
	}

	var (
		ports           = []string{":80", ":443"}
		defaultResponse = resp{Status: 0}
		wg              sync.WaitGroup
	)

	app := fiber.New(fiber.Config{})

	app.All("/*", func(c fiber.Ctx) error {
		log.Println(c.Request().String())

		return c.JSON(defaultResponse)
	})

	for _, p := range ports {
		wg.Add(1)
		go func(port string) {
			defer wg.Done()
			if err := app.Listen(port); err != nil {
				log.Printf("Can't start server on port %s: %v", port, err)
			}
		}(p)
	}

	wg.Wait()
}
