package main

import (
	"context"
	"encoding/json/v2"
	"os"

	"github.com/Agmer17/nalarcrawl"
)

func main() {
	crawler, err := nalarcrawl.New()
	if err != nil {
		panic(err)
	}

	data, err := crawler.GetAllByTopic(context.Background(), "prabowo", 2)
	if err != nil {
		panic(err)
	}

	file, err := os.Create("result.json")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	if err := json.MarshalWrite(file, data); err != nil {
		panic(err)
	}
}
