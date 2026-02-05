package main

import(
	"errors"
	"fmt"
	"io"
	"net/http"
	"encoding/json"
)

type locations struct {
	Count    int    		`json:"count"`
	Next     *string 		`json:"next"`
	Previous *string    `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(cfg *config) error {
	if cfg.Next == ""{
		return errors.New("No further entries")
	}
	getLocations(cfg, cfg.Next)
	return nil
}

func commandMapb(cfg *config) error {
	if cfg.Previous == ""{
		return errors.New("No previous entries")
	}
	getLocations(cfg, cfg.Previous)
	return nil
}

func getLocations(cfg *config, URL string) error {

	res, err := http.Get(URL)
	if err != nil {
		return err	
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if res.StatusCode > 299 {
		return fmt.Errorf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, data)
	}

	locs := locations{}
	
	err = json.Unmarshal(data, &locs)
	
	if err != nil {
		fmt.Println(err)
	}
	
	for _, result := range locs.Results {
		fmt.Println(result.Name)
	}

	if locs.Next != nil {
		cfg.Next = *locs.Next
	} else {
		cfg.Next = ""
	}

	if locs.Previous != nil {
		cfg.Previous = *locs.Previous
	} else {
		cfg.Previous = ""
	}
	return nil
}
