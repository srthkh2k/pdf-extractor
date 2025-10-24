package main

import (
	/*
		"bytes"
		"encoding/json"
		"fmt"
		"os"
		"os/exec"

		"github.com/orijtech/arxiv/v1"
		"github.com/orijtech/otils"
		"github.com/pdfcpu/pdfcpu/pkg/api"
	*/
	"fmt"
	"strings"

	"github.com/orijtech/arxiv/v1"
	"github.com/orijtech/otils"
)

// Fresh struct here to avoid sending
// unnecessary query string values from Query
type reqPage struct {
	Terms      string `json:"search_query"`
	Start      int64  `json:"start"`
	MaxResults int64  `json:"max_results"`
	ArticleIDs string `json:"id_list"`

	SortBy    arxiv.SortBy    `json:"sortBy"`
	SortOrder arxiv.SortOrder `json:"sortOrder"`
}

func toReqPage(q *arxiv.Query) *reqPage {
	return &reqPage{
		Terms:      q.Terms,
		Start:      q.PageNumber,
		SortBy:     q.SortBy,
		MaxResults: q.MaxResultsPerPage,
		ArticleIDs: strings.Join(q.ArticleIDs, ","),
		SortOrder:  q.SortOrder,
	}
}

func main() {
	q := &arxiv.Query{
		ArticleIDs: []string{"2412.10042v1", "2510.0042v3"},
		Terms:      "Machine Learning",
		Filters: []*arxiv.Filter{
			{
				Op: arxiv.OpAnd,
				Fields: []*arxiv.Field{
					{Author: "Adrian DelMaestro"},
					{Title: "Checkerboard"},
				},
			},
		},
		SortBy:    arxiv.SortByLastUpdatedDate,
		SortOrder: arxiv.SortDescending,
	}
	if vs, err := otils.ToURLValues(q); err == nil {
		fmt.Println(vs)
	} else {
		fmt.Printf("error toURLValues(): %v", err)
	}

	rp := toReqPage(q)
	if vs, err := otils.ToURLValues(rp); err == nil {
		fmt.Println(vs)
	} else {
		fmt.Printf("error toURLValues(): %v", err)
	}

	/*
		in := "2510.11713"
		dir := "."
		if err := api.ExtractContentFile(in, dir, []string{"1"}, nil); err != nil {
			fmt.Printf("error extracting content: %v", err)
			return
		}

		fmt.Println("Content extracted to:", dir)

		if err := api.ExtractMetadataFile(in, dir, nil); err != nil {
			fmt.Printf("error extracting metadata: %v", err)
			return
		}

		fmt.Println("Metadata extracted to: ", dir)

		f, err := os.ReadFile(in)
		if err != nil {
			panic(err)
		}

		if bookmarks, err := api.Bookmarks(bytes.NewReader(f), nil); err == nil {
			fmt.Printf("bookmarks: %#v", bookmarks)
			bytes, _ := json.Marshal(bookmarks)
			_ = os.WriteFile("bookmarks_"+in, bytes, os.ModeAppend)
		}

		if annotations, err := api.Annotations(bytes.NewReader(f), []string{"1"}, nil); err == nil {
			fmt.Printf("annotations: %#v", annotations)
			bytes, _ := json.Marshal(annotations)
			_ = os.WriteFile("annotations_"+in, bytes, os.ModeAppend)
		}

		if pdfinfo, err := api.PDFInfo(bytes.NewReader(f), in, []string{"1"}, true, nil); err == nil {
			fmt.Printf("pdfinfo: %#v", pdfinfo)
			bytes, _ := json.Marshal(pdfinfo)
			_ = os.WriteFile("pdfinfo_"+in, bytes, os.ModeAppend)
		}

		params := []string{
			"-f",
			"1",
			"-l",
			"1",
			"-", // Read from stdin
			"-", // Write to stdout
		}

		cmd := exec.Command("pdftotext", params...)
		cmd.Stdin = bytes.NewReader(f)

		var out bytes.Buffer
		cmd.Stdout = &out

		if err := cmd.Run(); err != nil {
			fmt.Printf("error executing pdftotext binary: %v", err)
			return
		}

		fmt.Println(out.String())
	*/
}
