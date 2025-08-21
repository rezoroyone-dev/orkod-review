package models

import (
	"PranicServer/database"
	"PranicServer/logger"
	"PranicServer/resources"
	"encoding/json"

	"github.com/gofiber/fiber/v2"
)

// SicknessNature is the database table
type SicknessNature struct {
	// gorm.Model
	ID uint32 `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
}

// Diagnostic is the sickness nature
type Diagnostic struct {
	ID               uint32 `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	Description      string `json:"description" gorm:"not null"`
	HealingFrequency string `json:"healingFrequency" gorm:"not null"`
	Protocol         string `json:"protocol" gorm:"not null"`
}

//TableName sets the table name
func (SicknessNature) TableName() string {
	return "sickness_natures"
}

// JSONSicknessNature is the struct
type JSONSicknessNature struct {
	// gorm.Model
	ID          uint32       `json:"id"`
	Description string       `json:"description"`
	Items       []Diagnostic `json:"items" `
}

// GetSicknessNatures returns the list of sickness natures by language
func GetSicknessNatures(c *fiber.Ctx) error {
	var err error
	db := database.GetConnection()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "ERROR: Can not access database, please try again later"})
	}

	type QueryInfo struct {
		Lang string `json:"lang"`
	}
	var queryInfo QueryInfo

	err = c.BodyParser(&queryInfo)
	logger.CatchJSONError(fiber.StatusBadRequest, c, err, "Failed to parse language from client")
	if err != nil {
		return nil
	}
	sicknessNatures, err := GetSicknessNaturesByLang(queryInfo.Lang)
	logger.CatchJSONError(fiber.StatusInternalServerError, c, err, "Unable to collect Sickness Nature data in server")
	if err != nil {
		return nil
	}
	return c.JSON(sicknessNatures)
}

//GetSicknessNaturesByLang returns the sickness nature by language
func GetSicknessNaturesByLang(lang string) ([]JSONSicknessNature, error) {
	var sicknessNatures []JSONSicknessNature
	var err error
	var data []byte

	switch lang {
	case "en":
		data, err = resources.ReadFile("/data/sicknessNature/sicknessNatures_en.json")
		break

	case "fr":
		data, err = resources.ReadFile("/data/sicknessNature/sicknessNatures_fr.json")
		break

	case "ar":
		data, err = resources.ReadFile("/data/sicknessNature/sicknessNatures_ar.json")
		break

	default:
		data, err = resources.ReadFile("/data/sicknessNature/sicknessNatures_en.json")
		break
	}
	if err != nil {
		return sicknessNatures, err
	}
	err = json.Unmarshal(data, &sicknessNatures)
	if err != nil {
		return sicknessNatures, err
	}
	return sicknessNatures, nil
}

// GetSicknessNature returns a single sickness nature by its ID and language
func GetSicknessNature(id uint32, lang string) (JSONSicknessNature, error) {
	var sicknessNature JSONSicknessNature
	var err error

	sicknessNatures, err := GetSicknessNaturesByLang(lang)
	if err != nil {
		return sicknessNature, err
	}

	for i := 0; i < len(sicknessNatures); i++ {
		if sicknessNatures[i].ID == id {
			return sicknessNatures[i], nil
		}
	}
	return sicknessNature, nil
}

// GetProtocolPDF returns the pdf file contents for a specific language and pdf file name
func GetProtocolPDF(c *fiber.Ctx) error {
	var err error

	type QueryInfo struct {
		Lang     string `json:"lang"`
		FileName string `json:"fileName"`
	}
	var queryInfo QueryInfo

	err = c.BodyParser(&queryInfo)
	logger.CatchJSONError(fiber.StatusBadRequest, c, err, "Failed to parse protocol request from client")
	if err != nil {
		return nil
	}

	var filePath = "/data/sicknessNature/protocols/" + queryInfo.Lang + "/" + queryInfo.FileName

	var pdfFileContents []byte
	pdfFileContents, err = resources.ReadFile(filePath)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	c.Set("Content-Type", "application/pdf")
	return c.Send(pdfFileContents)
}