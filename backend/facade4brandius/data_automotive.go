package facade4brandius

import "github.com/sneat-co/brandius/backend/dbo4brandius"

var autoMakers = map[string]dbo4brandius.Maker{
	"audi": {Title: "Audi"},
	"bmw":  {Title: "BMW"},
}
