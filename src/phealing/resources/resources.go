package resources

import (
	_ "PranicServer/resources/statik" // TODO: Replace with the absolute import path
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rakyll/statik/fs"
)

var statikFS http.FileSystem

func init() {
	var err error
	statikFS, err = fs.New()
	if err != nil {
		log.Fatal(err)
	}
}

// ReadFile reads a static file
func ReadFile(filePath string) ([]byte, error) {
	// Access individual files by their paths.
	r, err := statikFS.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	contents, err := ioutil.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return contents, nil
}

//GetStaticFS returns the static File system
func GetStaticFS() http.FileSystem {
	return statikFS
}

//Test is a test function
func Test(filePath string) {
	// fileContents, err := ReadFile("/data/sicknessNature/sicknessNatures_en.json")
	fileContents, err := ReadFile(filePath)
	if err != nil {
		log.Println(err)
	}
	fmt.Println(string(fileContents))
}

//StaticHandler is a .....
func StaticHandler(c *gin.Context) {
	p := c.Param("filepath")
	if p == "/" || p == "/app/" {
		p = "/app"
	}

	if p == "/app" {
		p = "/app/index.html"
	}

	if !strings.HasPrefix(p, "/app/") {
		// strings.Replace(p, "/app/", "/WebRoot/", 1)
		p = "/app" + p
	}

	data, err := ReadFile(p)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusNotFound, err)
		return
	}
	_, err = c.Writer.Write(data)
	if err != nil {
		fmt.Println(err)
	}
	return
}
