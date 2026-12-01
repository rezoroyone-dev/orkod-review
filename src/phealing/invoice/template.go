package invoice

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"

	"PranicServer/config"
	"PranicServer/utilities"
)

// jsonFileName is computed lazily so a missing config.json (e.g. during
// `go test`) does not cause a nil-pointer panic at package init time.
var jsonFileName string

func init() {
	root, err := config.GetDataRoot()
	if err != nil || root == "" {
		return
	}
	jsonFileName = root + utilities.GetPathSeparator() + "invoiceTemplate.json"
}

// SaveTemplate Writes the Invoice Template file invoiceTemplate.json based on the incoming JSON from client
func SaveTemplate(c fiber.Ctx) error {
	var err error

	type InvoiceTemplate struct {
		Contents string `json:"contents"`
	}

	var invoiceTemplate InvoiceTemplate

	if err := c.Bind().Body(&invoiceTemplate); err != nil {
		log.Debug(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "error parsing invoiceTemplate: " + err.Error()})
	}

	jsonString, err := json.Marshal(&invoiceTemplate)

	if err != nil {
		log.Debug("Error decoding Invoice Templates " + err.Error())
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// Ensure the target directory exists before writing (config AppRoot may
	// be a relative path whose dataRoot subdirectory is not yet created).
	if dir := filepath.Dir(jsonFileName); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Debug("Error creating invoice template directory " + err.Error())
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
	}

	err = os.WriteFile(jsonFileName, jsonString, os.ModePerm)
	if err != nil {
		log.Debug("Error Wrtiting Invoice Templates JSON file " + err.Error())
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"Saved": "Yes"})
}

// FetchTemplate sends the Invoice Template file invoiceTemplate.json contents
func FetchTemplate(c fiber.Ctx) error {
	jsonFileContents, err := os.ReadFile(jsonFileName)
	if err != nil {
		log.Debug("Error reading Invoice Templates JSON file in server" + err.Error())
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(string(jsonFileContents))
}
