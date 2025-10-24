package main

import (
	_ "bytes"
	_ "encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
)

func main() {
	dir := "/mnt/c/Users/Sarthak/Downloads/PAPERS/"
	outdir := dir + "META"

	entries, err := os.ReadDir(dir)
	if err != nil {
		panic(err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			fileName := entry.Name()

			if !strings.HasSuffix(fileName, ".pdf") {
				continue
			}

			/*
				f, err := os.ReadFile(dir + fileName)
				if err != nil {
					panic(err)
				}
			*/
			if err := api.ExtractContentFile(dir+fileName, outdir, []string{"1"}, nil); err != nil {
				fmt.Printf("error extracting content: %v", err)
			}

			fmt.Println("Content extracted to:", dir)

			/*
				if err := api.ExtractMetadataFile(dir+fileName, ".", nil); err == nil {
					fmt.Println("Metadata extracted to: ", ".")
				} else {
					fmt.Println(err)
				}

					if err := api.ExtractMetadata(bytes.NewReader(f), outdir, fileName, nil); err == nil {
						fmt.Println("Metadata extracted to: ", outdir)
					}
						if bookmarks, err := api.Bookmarks(bytes.NewReader(f), nil); err == nil {
							fmt.Printf("bookmarks: %#v", bookmarks)
							bytes, _ := json.Marshal(bookmarks)
							_ = os.WriteFile(dir+"bookmarks_"+fileName+".json", bytes, 0644)
						}

						if annotations, err := api.Annotations(bytes.NewReader(f), []string{"1"}, nil); err == nil {
							fmt.Printf("annotations: %#v", annotations)
							bytes, _ := json.Marshal(annotations)
							_ = os.WriteFile(dir+"annotations_"+fileName+".json", bytes, 0644)
						}

						if pdfinfo, err := api.PDFInfo(bytes.NewReader(f), fileName, []string{"1"}, true, nil); err == nil {
							fmt.Printf("pdfinfo: %#v", pdfinfo)
							bytes, _ := json.Marshal(pdfinfo)
							_ = os.WriteFile(dir+"pdfinfo_"+fileName+".json", bytes, 0644)
						}
			*/
		}
	}
}
