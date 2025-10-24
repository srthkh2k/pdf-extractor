package main

import (
	"fmt"
	"strings"

	"github.com/unidoc/unipdf/v4/contentstream"
	"github.com/unidoc/unipdf/v4/model"
)

func main() {
	parseContentStream("/mnt/c/Users/Sarthak/Downloads/PAPERS/2302.13971v1.pdf")

	parseContentStream("2510.11713")
}

func parseContentStream(path string) {
	reader, _, _ := model.NewPdfReaderFromFile(path, nil)
	page, _ := reader.GetPage(1)

	cs, err := page.GetContentStreams()
	if err != nil {
		panic(err)
	}

	parser := contentstream.NewContentStreamParser(strings.Join(cs, "\n"))

	ops, err := parser.Parse()
	if err != nil {
		panic(err)
	}

	// fmt.Println(ops.String())
	// fmt.Printf("parser output: %#v", ops)

	for _, op := range *ops {
		fmt.Printf("Operator: %s, Args: %v, Num Args: %v\n", op.Operand, op.Params, len(op.Params))
	}
}
