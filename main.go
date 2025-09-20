package main

import (
	"context"
	"io"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/textract"
	textracttypes "github.com/aws/aws-sdk-go-v2/service/textract/types"
	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
)

func main() {
	r := gin.Default()

    // Add CORS middleware
    r.Use(cors.New(cors.Config{
        AllowOrigins:     []string{"http://localhost:3000"},
        AllowMethods:     []string{"POST", "GET", "OPTIONS"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Content-Length", "Accept-Encoding", "X-CSRF-Token", "Authorization"},
        AllowCredentials: true,
    }))

	r.POST("/api/ocr", func(c *gin.Context) {
		file, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "File upload failed"})
			return
		}

		src, err := file.Open()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open file"})
			return
		}
		defer src.Close()

		buf, err := io.ReadAll(src)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read file"})
			return
		}

		// Load AWS Config
		cfg, err := config.LoadDefaultConfig(context.TODO())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "AWS Config error"})
			return
		}

		// Textract Client
		client := textract.NewFromConfig(cfg)

		// Call AWS Textract
		input := &textract.DetectDocumentTextInput{
			Document: &textracttypes.Document{
				Bytes: buf,
			},
		}

		result, err := client.DetectDocumentText(context.TODO(), input)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Textract error"})
			return
		}

		var text string
		for _, block := range result.Blocks {
			if block.BlockType == "LINE" {
				text += *block.Text + "\n"
			}
		}

		c.JSON(http.StatusOK, gin.H{"text": text})
	})

	r.Run(":8080") // Run on port 8080
}
