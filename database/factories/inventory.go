package factories

import (
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var Inventory = factory.New(func(fake *factory.Faker) models.Inventory {
	return models.Inventory{
		Name:         fake.Words(3),
		Quantity:     1,
		CurrentPrice: numeric.New(0, 0),
		Cost:         numeric.New(1999, 2),
		URL:          "https://www.tcgplayer.com/product/12345/magic-test-card",
	}
})
