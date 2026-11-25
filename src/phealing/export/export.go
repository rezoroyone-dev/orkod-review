package export

import (
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"

	"PranicServer/utilities"
)

// abc are the upper case characts from A to Z
const abc = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

func toCharStrConst(i int) string {
	return abc[i-1 : i]
}

func main() {
}

// CreateExcelFile generates an Excel file from provided two dim. array of strings and saves the file to filePath
func CreateExcelFile(cels [][]string, filePath string) (err error) {
	var numberOfColumns int = len(cels[0])
	var numberOfRows int = len(cels)

	f := excelize.NewFile()

	abcIndex := 1
	numberIndex := 1
	for i := 0; i < numberOfRows; i++ {
		for j := 0; j < numberOfColumns; j++ {
			celValueString := cels[i][j]
			isNumber, value := utilities.IsNumeric(celValueString)
			if !isNumber || strings.HasPrefix(celValueString, "0") || strings.HasPrefix(celValueString, "+") { // chzcking to see if the value is a phone number so it will be treated as a string NOT a number
				f.SetCellStr("Sheet1", toCharStrConst(abcIndex)+strconv.Itoa(numberIndex), celValueString)
			} else {
				f.SetCellValue("Sheet1", toCharStrConst(abcIndex)+strconv.Itoa(numberIndex), value)
			}
			abcIndex++
		}
		abcIndex = 1
		numberIndex++
	}

	err = f.SaveAs(filePath)
	if err != nil {
		return err
	}
	return nil
}