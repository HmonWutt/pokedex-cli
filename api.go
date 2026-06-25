package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Response struct {
	Count        int      `json:"count"`
	NextPage     string   `json:"next"`
	PreviousPage string   `json:"previous"`
	Results      []Result `json:"results"`
}

type Result struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Location struct {
	Name string
}

func getLocations(url string) (Response, error) {
	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Response{}, err
	}
	req.Header.Add("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return Response{}, err
	}
	defer res.Body.Close()
	fmt.Println(res.StatusCode)
	var response Response
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&response)
	if err != nil {
		fmt.Println("Error decoding response", err)
		return Response{}, err
	}
	logResources(response)
	return response, nil
}

func logResources(resources Response) {
	for _, resource := range resources.Results {
		jsonResource, err := json.Marshal(resource)
		if err != nil {
			fmt.Println("Error marshalling resource:", err)
			continue
		}
		fmt.Printf(" - %s\n", jsonResource)
	}
}
