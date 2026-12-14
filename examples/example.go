package main

import (
	"context"
	"fmt"

	"encoding/json/v2"

	"github.com/Agmer17/nalarcrawl"
)

func main() {
	crawler, err := nalarcrawl.New()
	if err != nil {
		panic(err)
	}

	data, err := crawler.GetOneByTopic(context.Background(), "asjkdbahsbdasdhavsdha")
	if err != nil {
		panic(err)
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(jsonData))
}
