package main

import (
    "github.com/gofiber/fiber/v2"
    "github.com/sugeng/todo-app/database"
)

func main() {
    database.Connect()
    app := fiber.New()
    app.Listen(":3000")
}