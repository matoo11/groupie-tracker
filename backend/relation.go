package hello

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
)

// type relati struct {

// }
type relatio struct {
	Id        int                 `json: "id"`
	Locations map[string][]string `json:"datesLocations"`
}

type relation struct {
	Index []relatio `json:"index"`
}

func Relation() relation {

	var a relation
	url := "https://groupietrackers.herokuapp.com/api/relation"

	test, err := http.Get(url)

	if err != nil {

		fmt.Print("eroor")

	}
	defer test.Body.Close()

	if test.StatusCode != http.StatusOK {
		log.Fatalf("Unexpected status code: %d", test.StatusCode)
	}

	body, err := ioutil.ReadAll(test.Body)
	// fmt.Println(body)

	e := json.Unmarshal(body, &a)
	if e != nil {
		// fmt.Println(body)
		fmt.Println("here")
		fmt.Println("eroor")

	}

	return a
}
