package main

import (
	"log"
	"net/url"
)

type PageData struct {
	URL            string
	H1             string
	FirstParagraph string
	OutgoingLinks  []string
	ImageURLs      []string
}

func extractPageData(html, pageURL string) PageData {

	pageData := PageData{}
	pageData.URL = pageURL
	pageData.H1 = getH1FromHTML(html)
	pageData.FirstParagraph = getFirstParagraphFromHTML(html)
	baseURL, err := url.Parse(pageURL)
	if err != nil {
		log.Println("error parsing URL:", err)
		return pageData
	}
	pageData.OutgoingLinks, err = getURLsFromHTML(html, baseURL)
	if err != nil {
		pageData.OutgoingLinks = nil
	}
	pageData.ImageURLs, err = getImagesFromHTML(html, baseURL)
	if err != nil {
		pageData.ImageURLs = nil
	}

	return pageData
}
