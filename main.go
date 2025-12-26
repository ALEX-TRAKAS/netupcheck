package main

import (
	"fmt"
	"net/http"
	"time"
)

var urls = []string{
	"https://www.google.com/generate_204",
	"https://1.1.1.1",
}

func isInternetUp() bool {
	client := http.Client{Timeout: 3 * time.Second}

	for _, url := range urls {
		req, _ := http.NewRequest("HEAD", url, nil)
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
			return true
		}
	}
	return false
}

func monitorInternet(interval time.Duration) {
	for {
		up := isInternetUp()
		fmt.Printf("[%s] Internet UP: %v \n", time.Now().Format(time.RFC3339), up)
		time.Sleep(interval)
	}
}

func main() {

	go monitorInternet(60 * time.Second)

	select {}
}
