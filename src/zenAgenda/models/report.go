package models

import (
	"Agenda/config"
	"Agenda/logger"
	"Agenda/utils"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-pdf/fpdf"
)

const dateFormat = "02-01-2006" // "dd-MM-YYYY"
type InfoStruct struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Range     string    `json:"range"`
	StartDate time.Time `json:"startDate"`
	EndDate   time.Time `json:"endDate"`
}

type CycleDay struct {
	Data      InfoStruct
	StartDate time.Time `json:"startDate"`
	EndDate   time.Time `json:"endDate"`
}

var daysCycleFileName = config.GetDataRoot() + utils.GetPathSeparator() + "assets/cycleDays.json"
var cycleDays []CycleDay

// SetDaysCycleFileName overrides the cycleDays.json path for testing.
func SetDaysCycleFileName(path string) {
	daysCycleFileName = path
}

// GenerateAgenda generates the agenda file and sends back the file to client
func GenerateAgenda(c *gin.Context) {
	type QueryData struct {
		BirthDate string `json:"birthDate"`
		Year      int    `json:"year"`
		Language  string `json:"language"`
	}

	var data QueryData
	err := c.BindJSON(&data)
	logger.CatchJSONError(http.StatusBadRequest, c, err, "error parsing json request data from client")
	if c.IsAborted() {
		return
	}

	log.Println("Query Info: " + data.BirthDate + " " + data.Language + " " + strconv.Itoa(data.Year))

	// Ensure reports directory exists
	reportsDir := config.GetDataRoot() + "/reports"
	if _, err := os.Stat(reportsDir); os.IsNotExist(err) {
		log.Printf("WARNING: Reports directory does not exist, creating: %s\n", reportsDir)
		err = os.MkdirAll(reportsDir, 0755)
		if err != nil {
			logger.CatchJSONError(http.StatusInternalServerError, c, err, "Failed to create reports directory")
			return
		}
	}

	fileName := "agenda_" + data.BirthDate + ".pdf"
	var filePath string = reportsDir + "/" + fileName

	err = generateReport(data.BirthDate, data.Language, data.Year, filePath)
	if err != nil {
		logger.CatchJSONError(http.StatusInternalServerError, c, err, "failed to generate report")
		return
	}
	/*
		// send the excel file back to client
		response := c.Request.Response

		reader := response.Body
		contentLength := response.ContentLength
		contentType := response.Header.Get("Content-Type")

		extraHeaders := map[string]string{
			"Content-Disposition": `attachment; filename="Report.xlsx"`,
		}
		c.DataFromReader(http.StatusOK, contentLength, contentType, reader, extraHeaders)
	*/
	// you may send the file path to client so that it can download it even if we plan to generate a random file names to avoid concurrent access issues (multiple users working on the same time)
	c.FileAttachment(filePath, fileName)
	// c.JSON(http.StatusOK, "Report generated successfully, go ahead and downlod it now")
}

func generateReport(birthDate string, lang string, calendarYear int, filePath string) error {

	startDate, err := time.Parse(dateFormat, birthDate)
	if err != nil {
		log.Printf("ERROR: Failed to parse birthDate '%s' with format '%s': %v", birthDate, dateFormat, err)
		return err
	}
	_, month, day := startDate.Date()

	startDate = time.Date(calendarYear, month, day, 0, 0, 0, 0, time.Local)

	daysCycleJson := ReadJsonFile()
	if daysCycleJson == nil || len(daysCycleJson) == 0 {
		log.Printf("ERROR: No cycle days data found in %s", daysCycleFileName)
		return fmt.Errorf("cycleDays.json is missing or empty")
	}

	pdf := fpdf.New("l", "mm", "A4", "")
	pageWidth, pageHeight := pdf.GetPageSize()
	pdf.SetMargins(10, 10, 10)

	/* 	pdf.AddFont("Comic Sans MS", "Bold", "assets/fonts/comicbd.ttf")
	   	if !pdf.Ok() {
	   		fmt.Println(pdf.Error().Error())
	   		panic(pdf.Error())
	   	}

	// Courier" , "Helvetica" or "Arial" , "Times"
	// pdf.SetFont("Comic Sans MS", "B", 14)
	*/
	pdf.SetFont("Arial", "B", 14)

	for i := 0; i < len(daysCycleJson); i++ {
		cycleDay := &daysCycleJson[i]
		s := cycleDay.Range
		startDay, err := strconv.Atoi(strings.Split(s, "-")[0])
		if err != nil {
			fmt.Println(err.Error())
			return err
		}
		endDay, err := strconv.Atoi(strings.Split(s, "-")[1])
		if err != nil {
			fmt.Println(err.Error())
			return err
		}

		cycleDay.StartDate = startDate.AddDate(0, 0, startDay)
		cycleDay.EndDate = startDate.AddDate(0, 0, endDay)

		// fmt.Println("cycleDay.startDate: ", cycleDay.data.StartDate.Format(dateFormat))
		// strDate := startDate.Format(dateFormat)
	}

	yearStart := time.Date(calendarYear, 1, 1, 0, 0, 0, 0, time.Local)
	yearEnd := time.Date(calendarYear, 12, 31, 0, 0, 0, 0, time.Local)

	// normalizing the year to be only one year
	// for i := 0; i < len(daysCycleJson); i++ {
	// 	cycleDay := &daysCycleJson[i]
	// 	cycleDay.StartDate = time.Date(calendarYear, cycleDay.StartDate.Month(), cycleDay.StartDate.Day(), 0, 0, 0, 0, time.Local)
	// 	cycleDay.EndDate = time.Date(calendarYear, cycleDay.EndDate.Month(), cycleDay.EndDate.Day(), 0, 0, 0, 0, time.Local)

	// 	fmt.Println("ID: " + strconv.Itoa(cycleDay.ID))
	// 	fmt.Println(cycleDay.StartDate.Format(dateFormat))
	// 	fmt.Println(cycleDay.EndDate.Format(dateFormat))
	// 	fmt.Println("----------")
	// }

	// for i := 0; i < len(daysCycleJson); i++ {
	// 	cycleDay := daysCycleJson[i]
	// 	fmt.Println("ID: " + strconv.Itoa(cycleDay.ID))
	// 	fmt.Println(cycleDay.StartDate.Format(dateFormat))
	// 	fmt.Println(cycleDay.EndDate.Format(dateFormat))
	// 	fmt.Println("----------")
	// }

	for dailyDate := yearStart; dailyDate.Before(yearEnd) || dailyDate.Equal(yearEnd); dailyDate = dailyDate.AddDate(0, 0, 1) {

		for i := 0; i < len(daysCycleJson); i++ {
			cycleDay := daysCycleJson[i]
			for tmpDate := cycleDay.StartDate; tmpDate.Before(cycleDay.EndDate) || tmpDate.Equal(cycleDay.EndDate); tmpDate = tmpDate.AddDate(0, 0, 1) {
				tmpCycleDate := time.Date(calendarYear, tmpDate.Month(), tmpDate.Day(), 0, 0, 0, 0, time.Local)
				if dailyDate.Equal(tmpCycleDate) {
					// if tmpCycleDate.Format(dateFormat) == "05-05-2022" {
					// 	fmt.Println("Only Once" + tmpCycleDate.Format(dateFormat))
					// }
					pdf.AddPage()
					imageFileName := config.GetDataRoot() + "/assets/images/" + lang + "/Slide" + strconv.Itoa(cycleDay.ID) + ".JPG"

					// Check if image exists
					if _, err := os.Stat(imageFileName); os.IsNotExist(err) {
						log.Printf("WARNING: Image not found: %s - Skipping page", imageFileName)
						// Add a text page instead
						pdf.SetFont("Arial", "", 12)
						pdf.Text(10, 10, "Image missing: "+imageFileName)
						pdf.Text(10, 20, cycleDay.Title)
						pdf.Text(10, 30, dailyDate.Format(dateFormat))
					} else {
						pdf.Image(imageFileName, 0, 0, pageWidth, pageHeight, false, "", 0, "")
						pdf.SetFont("Arial", "B", 14)
						pdf.Text(46, 32, dailyDate.Format(dateFormat))
					}
					// fmt.Println(imageFileName)
					// x := 40.0
					// leftMargin, _, _, _ := pdf.GetMargins()
					// // x := width - (leftMargin + rightMargin + float64(len(cycleDay.Title)))
					// x := leftMargin
					// pdf.SetXY(x, 10)
					// pdf.Write(x, cycleDay.Title)
					// pdf.Ln(15)
					// wd := pdf.GetStringWidth(cycleDay.Body) + rightMargin
					// pdf.SetX((pageWidth - wd) / 2)
					// pdf.SetY(5)

					// x = width/2 - (leftMargin + rightMargin + float64(len(cycleDay.Body)))
					// pdf.SetXY(x, 15)

					// pdf.CellFormat(50, 8, cycleDay.Body, "0", 0, "L", false, 0, "")
					// pdf.Cell(x, 15, "cell "+cycleDay.Body)
					// pdf.Write(0, cycleDay.Body)
					// pdf.SetXY(x, 20)
					// pdf.Ln(5)
					// pdf.Write(5, "This is a\ntest oK")

					// pdf.SetFontSize(20)
					// pdf.CellFormat(0, 8, cycleDay.Title, "0", 0, "L", false, 0, "")
					break
				}
			}
		}

		// pdf.SetY(3)
		// pdf.SetX((pageWidth / 2) + (leftMargin * 5))
		// // pdf.CellFormat(0, 8, "Center text:", "0", 0, "C", false, 0, "")
		// // pdf.SetX(leftMargin)
		// // pdf.CellFormat(0, 8, cycleDay.Body, "0", 20, "R", false, 0, "")
		// pdf.SetFontSize(14)
		// pdf.MultiCell(0, 6, cycleDay.Body, "0", "L", false)
	}
	// startDate = startDate.AddDate(0, 0, 1) // adding one day

	err = pdf.OutputFileAndClose(filePath)
	if err != nil {
		return err
	}
	return nil
}

/////////////// Agenda ///////////////////////

// private static cycleDays: CycleDay[] = (<CycleDay[]>cycleDays);
// constructor( ) { }
func getCycleDays(birthDate time.Time) []CycleDay {
	// let counter:number = 1
	// this.cycleDays = cycleDays

	for i := 0; i <= len(cycleDays); i++ {
		cycleDay := cycleDays[i]

		s := cycleDay.Data.Range

		startDay, err := strconv.Atoi(strings.Split(s, "-")[0])
		if err != nil {
			fmt.Println(err.Error())
			continue
		}
		endDay, err := strconv.Atoi(strings.Split(s, "-")[1])
		if err != nil {
			fmt.Println(err.Error())
			continue
		}

		// t := time.Now() //.Truncate(time.Millisecond)
		// // removing time from current dateTime to avoid conversion errors
		// currentTime := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())

		cycleDay.StartDate = birthDate.AddDate(0, 0, startDay)
		cycleDay.EndDate = birthDate.AddDate(0, 0, endDay)

		fmt.Println("cycleDay.startDate: ", cycleDay.StartDate.Format(dateFormat))
	}
	return cycleDays
}

func ReadJsonFile() []InfoStruct {
	var jsonData []InfoStruct

	file, err := ioutil.ReadFile(daysCycleFileName)

	if err != nil {
		fmt.Println("Error reading cycleDays.json file: ", err)
		log.Println(err.Error())
		return nil
	}

	err = json.Unmarshal(file, &jsonData)

	if err != nil {
		log.Print(err.Error())
		return nil
	}

	return jsonData
}
