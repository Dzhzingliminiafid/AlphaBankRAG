package app

import (
	"AlphaBankRAG/pkg/db"
	"AlphaBankRAG/pkg/ollama"
	"context"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"time"
)

func ImportData() {
	fmt.Println("data import")

	databaseURL := "postgresql://postgres:Tgsv67psnm@localhost:5432/postgres?sslmode=disable"
	emdHost := "http://localhost:11434"
	embModel := "nomic-embed-text"

	embeddingBackend := ollama.NewEmbedder(emdHost, embModel, 30*time.Second)
	vectorDB, err := db.NewPGVector(databaseURL)
	if err != nil {
		log.Fatalf("db error: %v", err)
	}
	defer vectorDB.Close()

	ctx := context.Background()

	err = vectorDB.CreateTable(ctx)
	if err != nil {
		log.Fatalf("table error: %v", err)
	}

	file, err := os.Open("Websites.csv")
	if err != nil {
		log.Fatalf("csv open: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		log.Fatalf("csv read: %v", err)
	}

	startIndex := 0
	if len(records) > 0 && records[0][0] == "web_id" {
		startIndex = 1
	}

	successCount := 0
	errorCount := 0

	for i, record := range records[startIndex:] {
		if len(record) < 5 {
			fmt.Printf("skip row %d\n", i+startIndex+1)
			errorCount++
			continue
		}

		webID, url, kind, title, text := record[0], record[1], record[2], record[3], record[4]

		fmt.Printf("[%d/%d] %s\n", i+1, len(records)-startIndex, title)

		embedding, err := embeddingBackend.Embed(ctx, text)
		if err != nil {
			errorCount++
			continue
		}

		metadata := map[string]interface{}{
			"web_id":  webID,
			"url":     url,
			"kind":    kind,
			"title":   title,
			"content": text,
		}

		docID := fmt.Sprintf("web_%s", webID)
		err = vectorDB.SaveEmbeddings(ctx, docID, embedding, metadata)
		if err != nil {
			fmt.Printf("save error: %v\n", err)
			errorCount++
			continue
		}

		fmt.Printf("saved: %s\n", title)
		successCount++

		time.Sleep(100 * time.Millisecond)
	}

	fmt.Printf("success: %d, errors: %d\n", successCount, errorCount)

	showResults(ctx, vectorDB)
}

func showResults(ctx context.Context, vectorDB *db.PGVector) {
	fmt.Printf("results")
}
