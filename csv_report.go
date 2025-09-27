package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

func writeCSVReport(pages map[string]PageData, filename string) error {
	if len(pages) == 0 {
		fmt.Println("No data to write to CSV")
		return nil
	}

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("error creating file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{
		"page_url",
		"h1",
		"first_paragraph",
		"outgoing_link_urls",
		"image_urls",
	}

	err = writer.Write(header)
	if err != nil {
		return fmt.Errorf("error writing report header to file: %w", err)
	}

	for _, page := range pages {
		row := []string{
			page.URL,
			page.H1,
			page.FirstParagraph,
			strings.Join(page.OutgoingLinks, ";"),
			strings.Join(page.ImageURLs, ";"),
		}

		err = writer.Write(row)
		if err != nil {
			return fmt.Errorf("error writing report to file: %w", err)
		}
	}
	fmt.Printf("Report written to %s\n", filename)
	return nil
}
