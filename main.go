package main 

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func main() {
	url := "https://eldenring.fanapis.com/api"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	fmt.Println(string(body))
}
