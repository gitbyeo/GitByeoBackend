package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/janghanul090801/GitByeo/usecase/farm"
)

func NewFarmHandler(app fiber.Router, farmService farm.UseCase) {
	app.Get("/")
}
