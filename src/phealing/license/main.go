// https://github.com/jaypipes/ghw
// https://github.com/shirou/gopsutil

// license files should be uploaded using the front end
// Check if users are changing the system date,compare a file last modified date

package license

import (
	"PranicServer/config"
	"PranicServer/database"
	"PranicServer/logger"
	"PranicServer/utilities"
	"errors"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"
	"io/ioutil"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jaypipes/ghw"
)

// IsLicenseOK represents the license status, expired or still valid
var IsLicenseOK bool = false
var expirationDate string = ""

// var debug bool = false

var pathSep string = utilities.GetPathSeparator()

const passPhrase string = "MAROC-_-PER@/ptc+1980*"

var parentDir string
var licenseFile string
var licenseRequestFile string

func init() {
	/*
		configParams := config.GetConfigParams()
		if configParams.Debug == "true" {
			debug = true
		}
	*/
	parentDir = config.GetDataRoot() + pathSep + "licenseFiles" + pathSep
	licenseFile = parentDir + "license.dat"
	licenseRequestFile = parentDir + "licenseRequest.dat"

	// check the license
	IsExpired()
}

// UploadLicenseFile uploads license file to server, as ./licenseFiles/license.dat
func UploadLicenseFile(c *gin.Context) {
	db := database.GetConnection()
	if db == nil {
		c.JSON(500, "ERROR: Can not acess database, please try again later")
		return
	}
	// defer db.Close()

	// Multipart form
	form, err := c.MultipartForm()
	if err != nil {
		log.Println(err)
		c.String(http.StatusBadRequest, fmt.Sprintf("get form err: %s", err.Error()))
		return
	}
	files := form.File["files"]

	_, err = os.Stat(parentDir)
	if err != nil {
		if err := os.MkdirAll(parentDir, os.ModeDir); err != nil {
			log.Println(err)
			fmt.Printf("Error occured while creating file path %s: %s", parentDir, err.Error())
			return
		}
	}

	for _, file := range files {
		if file.Filename == "" {
			continue
		}
		filename := filepath.Base(file.Filename)
		if err := c.SaveUploadedFile(file, parentDir+filename); err != nil {
			log.Println(err)
			c.String(http.StatusBadRequest, fmt.Sprintf("Error occured while uploading license file: %s", err.Error()))
			return
		}
	}
	if len(files) > 0 {
		//c.String(http.StatusOK, fmt.Sprintf("Uploaded successfully %d files with fields email=%s and PersonID=%s.", len(files), email, PersonID))
		if IsExpired() {
			c.JSON(200, "Error: License File is uploaded but it is not valid")
		} else {
			c.JSON(200, "License File is uploaded successfully and it is valid")
		}
	} else {
		c.JSON(http.StatusBadRequest, "Client Error: Nothing was uploaded!!!")
	}
}

/*Status returns license status as a string
 */
func Status(c *gin.Context) {
	var Licese struct {
		Status         string `json:"status"` // could be "expired" OR "OK"
		ExpirationDate string `json:"expirationDate"`
	}

	// if IsExpired() {
	if !IsLicenseOK {
		Licese.Status = "expired"
	} else {
		// _, _, end := readLicenseFile(licenseFile)
		Licese.Status = "OK"
		Licese.ExpirationDate = expirationDate
	}
	c.JSON(200, Licese)
}

// CheckLicense small license check based on last boolean state only
func CheckLicense(c *gin.Context) {
	if !IsLicenseOK {
		c.AbortWithError(580, errors.New("license is expired"))
		return
	}
}

// PerformLicenseChecks heavy license checks, to be carried out every 24 hours
func PerformLicenseChecks() {
	log.Println("Performing license validation checks...")
	if IsExpired() {
		log.Println("License is expired or not valid")
		IsLicenseOK = false
	} else {
		IsLicenseOK = true
		log.Println("license is OK")
	}
}

/*IsExpired returns true if license is expired, otherwise returns false
It collects the first hard disk unique ID then compare it to the first line in the decrypted license file
Then checks the validity of start and end date
**/
func IsExpired() bool {
	// log.Println("IsExpired() invoked")
	isExpired := false

	diskUID := getDiskUID()

	// check if licenseFile exists first
	fileInfo, err := os.Stat(licenseFile)
	if os.IsNotExist(err) || fileInfo.IsDir() {
		fmt.Println("Error: License File does not exist " + err.Error())
		log.Println("Error: License File does not exist " + err.Error())
		return true
	}

	uid, start, end := readLicenseFile(licenseFile)

	if len(uid) == 0 || len(start) == 0 || len(end) == 0 || uid != diskUID {
		isExpired = true
	}
	expirationDate = end

	// ciphertext := encrypt([]byte(diskUID), passPhrase)
	// fmt.Println(string(ciphertext))

	// plainText := decrypt(ciphertext, passPhrase)
	// fmt.Println(string(plainText))

	// checking trial period for 30 days
	t := time.Now() //.Truncate(time.Millisecond)
	// removing milliSeconds from current time to avoid conversion errors in the front end Moment library
	currentTime := time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, t.Location())

	// date formate is dd-mm-yyyy hh:mm, it is better to read the date as string and add the hour:minute to it as 23:59
	// expirationTime, err := time.Parse("02-01-2006 15:04", "04-04-2020 23:59")
	startTime, err := time.Parse("02-01-2006 15:04", start+" 00:00")
	if err != nil {
		log.Println("Error: " + err.Error())
	}

	expirationTime, err := time.Parse("02-01-2006 15:04", end+" 23:59")
	if err != nil {
		log.Println("Error: " + err.Error())
	}

	if startTime.After(expirationTime) {
		isExpired = true
	}

	if currentTime.After(expirationTime) || currentTime.Before(startTime) {
		isExpired = true
	}

	IsLicenseOK = !isExpired

	return isExpired
}

// getDiskUID returns the first hard disk unique ID based on disk model + serial number separated by hyphen '-'
func getDiskUID() string {
	block, err := ghw.Block()
	if err != nil {
		log.Fatalln("Error getting hardware info", err)
	}

	var diskUID string = ""

	for _, disk := range block.Disks {
		storageController := disk.StorageController
		driveType := disk.DriveType

		if storageController == ghw.STORAGE_CONTROLLER_UNKNOWN || driveType == ghw.DRIVE_TYPE_UNKNOWN {
			continue
		}
		diskSerial := disk.SerialNumber
		diskModel := disk.Model
		diskUID = diskModel + "-" + diskSerial

		break
	}

	if len(diskUID) > 0 {
		// fmt.Println("Serial for first disc", diskSerial)
		// fmt.Println("diskModel for first disc", diskModel)
		// fmt.Println("UID for first disc", diskUID)
		return diskUID
	}

	return diskUID
}

func createHash(key string) []byte {
	// hasher := md5.New()
	// hasher.Write([]byte(key))
	// return hex.EncodeToString(hasher.Sum(nil))
	hash := sha256.Sum256([]byte(key))
	return hash[:]
}

func encrypt(data []byte, passphrase string) []byte {
	block, err := aes.NewCipher([]byte(createHash(passphrase)))
	if err != nil {
		logger.CatchError(err)
		panic(err.Error())
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		logger.CatchError(err)
		panic(err.Error())
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		logger.CatchError(err)
		panic(err.Error())
	}
	ciphertext := gcm.Seal(nonce, nonce, data, nil)
	return ciphertext
}

func decrypt(data []byte, passphrase string) []byte {
	key := []byte(createHash(passphrase))
	block, err := aes.NewCipher(key)
	if err != nil {
		logger.CatchError(err)
		panic(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		logger.CatchError(err)
		panic(err.Error())
	}
	nonceSize := gcm.NonceSize()
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		logger.CatchError(err)
		panic(err.Error())
	}
	return plaintext
}

// encryptToFile encrypts an array of bytes to a file
func encryptToFile(filename string, data []byte, passphrase string) {
	f, err := os.Create(filename)
	if err != nil {
		logger.CatchError(err)
		panic(err.Error())
	}
	defer f.Close()
	f.Write(encrypt(data, passphrase))
}

/*
// encryptFile encrypts a file to another file, reads a file and encrypts, wrtites the output in another file
func encryptFile(destFilename string, sourceFilename string, passphrase string) {
	data, err := ioutil.ReadFile(sourceFilename)
	f, err := os.Create(destFilename)
	if err != nil {
		logger.CatchError(err)
		panic(err.Error())
	}
	defer f.Close()
	f.Write(encrypt(data, passphrase))
}
*/
// It creates an unencrypted license File from source plain text file
func decryptFile(filename string, passphrase string) []byte {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		logger.CatchError(err)
		panic(err.Error())
	}
	return decrypt(data, passphrase)
}

// decrypts and reads a license file then collects the info
func readLicenseFile(licenseFile string) (diskUID string, startTime string, endTime string) {
	var uID, start, end string
	var decrypted []byte = decryptFile(licenseFile, passPhrase)
	strOutput := string(decrypted)
	for _, line := range strings.Split(strings.TrimSuffix(strOutput, "\n"), "\n") {
		// fmt.Println(line)
		tmpLine := strings.Split(strings.TrimSpace(line), "=")
		switch tmpLine[0] {
		case "uID":
			uID = tmpLine[1]

		case "start":
			start = tmpLine[1]

		case "end":
			end = tmpLine[1]
		}
	}
	return uID, start, end
}

// CreateLicenseRequestFile creates an encrypted file containing the diskUID
func createLicenseRequestFile() {
	diskUID := getDiskUID()
	contents := "uID=" + diskUID
	encryptToFile(licenseRequestFile, []byte(contents), passPhrase)
}

// CreateLicenseRequest creates a license request file and sends it to the client
func CreateLicenseRequest(c *gin.Context) {
	createLicenseRequestFile()

	/*
		db := database.GetConnection()
		if db == nil {
			c.JSON(500, "ERROR: Can not acess database, please try again later")
			return
		}
		// defer db.Close()
		var healer Healer

		var userInfo struct {
			PersonID uint32 `json:"personID"`
		}
		if err := c.BindJSON(&userInfo); err != nil {
			log.Println(err)
			c.JSON(400, "error parsing personID value for healer: "+err.Error())
			return
		}

		healer.PersonID = userInfo.PersonID

		if creationError := db.Create(&healer).Error; creationError != nil {
			log.Println(creationError)
			fmt.Println("error storing healer data in Database: ", creationError)
			c.JSON(402, "ERROR: storing healer data in Database:"+creationError.Error())
			return
		}

		var createdHealer Result
		selectStatment := "healers.id, persons.id as person_id, persons.first_name, persons.last_name, persons.phone"
		joinStatment := "INNER JOIN healers on healers.personID = persons.id"
		err := db.Table("persons").Select(selectStatment).Joins(joinStatment).Where("healers.id = ?", healer.ID).Scan(&createdHealer).Error
		if err != nil {
			fmt.Println(err)
			log.Println(err)
			c.AbortWithStatus(404)
			return
			c.JSON(400, err.Error())
		} else {
			c.JSON(200, createdHealer)
		}
	*/

	/*
		func test() {
			log.Println("Collecting MotherBoard Serial number")

				// check if windows or linux system

				if windows {
					out, err := exec.Command("wmic", "bios", "get", "serialnumber").Output() // Serial Number: 190449763613001
				}
				out, err := exec.Command("dmidecode", "-t", "baseboard").Output() // Serial Number: 190449763613001
				if err != nil {
					log.Println("Error occurred:", err)
					return
				}
				output := string(out)
				//log.Println("output is:", output)
				lines := strings.Split(output, "\n")
				for i := range lines {
					if strings.Contains(lines[i], "Serial Number") {
						log.Println("index is ", i)
						serial := strings.TrimSpace(lines[i])
						serial = strings.Split(serial, " ")[2]
						log.Println("serial is:", serial)
					}

				}
				for _, l := range strings.Split(string(out), "\n") {
					log.Println("output is ", strings.TrimSpace(l))
					if strings.Contains(l, "Serial Number") {
						s := strings.Split(l, " ")
						fmt.Printf("%s\n", s[len(s)-1])
					}
				}

		}
	*/
}
