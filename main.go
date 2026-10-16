package main

import (
	"encoding/json"
	"log"
	"os"

	"go-pdf/models"
	"go-pdf/pdf"
)

func main() {
	data, err := os.ReadFile("data/resume.json")
	if err != nil {
		log.Fatal(err)
	}

	var resume models.Resume

	err = json.Unmarshal(data, &resume)
	if err != nil {
		log.Fatal(err)
	}

	err = pdf.GenerateResume(
		resume,
		"resume.pdf",
	)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Resume generated successfully: resume.pdf")
}
