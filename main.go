package main

import (
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.POST("/upload", handleUpload)

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

func handleUpload(c *gin.Context) {
	form, err := c.MultipartForm()

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

		return
	}

	files := form.File["files"]

	for _, file := range files {
		err := saveFile(file)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})

			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"status": "files uploaded successfully"})

}

func saveFile(fileHeader *multipart.FileHeader) error {
	fmt.Println("Saving file:", fileHeader.Filename)

	src, err := fileHeader.Open()
	if err != nil {
		return err
	}

	defer src.Close()

	dstPath := filepath.Join("./destination", fileHeader.Filename)
	dst, err := os.Create(dstPath)
	if err != nil {
		return err
	}

	defer dst.Close()

	// Copy the uploaded file to the destination file
	_, err = io.Copy(dst, src)
	if err != nil {
		return err
	}

	return nil

}
