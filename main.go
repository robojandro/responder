package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"
)

func main() {
	var responseFilePath string
	flag.StringVar(&responseFilePath, "response_file", "responses.json",
		"JSON file containing responses for each kind of supported request type")

	var constantDelay uint64
	flag.Uint64Var(&constantDelay, "constant_delay", 0,
		"how long to delay every response by in milliseconds")

	var randomDelay uint64
	flag.Uint64Var(&randomDelay, "random_delay", 0,
		"how long to randomly delay responses upto in milliseconds")

	flag.Parse()

	if constantDelay != 0 && randomDelay != 0 {
		log.Fatalln("-constant_delay and -random_delay are mutually exclusive options")
	}

	if responseFilePath == "" {
		log.Fatalln("-response_file must be set to a valid file path")
	}

	contents, err := os.ReadFile(responseFilePath)
	if err != nil {
		log.Fatalf("problem reading the -response_file '%s': %s\n", responseFilePath, err.Error())
	}

	if len(contents) == 0 {
		log.Fatalf("-response_file '%s' cannot be zero-length\n", responseFilePath)
	}
	log.Printf("contents: %s\n", contents)

	var responses responseLists

	if err := json.Unmarshal(contents, &responses); err != nil {
		log.Fatalf(
			"failed unmarshalling contents of response_file '%s': %s\n",
			responseFilePath,
			err.Error(),
		)
	}

	// require at least "get" requests to have some responses
	if len(responses["get"]) == 0 {
		log.Fatalf(
			"-response_file '%s' must contain at least one 'get' resonse\n",
			responseFilePath,
		)
	}

	seed := rand.NewSource(time.Now().UnixNano())

	srv := server{
		responses:     responses,
		rander:        rand.New(seed),
		constantDelay: constantDelay,
		randomDelay:   randomDelay,
	}

	http.HandleFunc("/fetch", srv.answerGet)

	port := ":8080"
	log.Printf("starting to listen on port %s\n", port)

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Printf("error trying to start listening on port %s: %s\n", port, err.Error())
	}
}

type responseLists map[string][]map[string]string

type server struct {
	rander        *rand.Rand
	responses     responseLists
	constantDelay uint64
	randomDelay   uint64
}

func (srv server) answerGet(w http.ResponseWriter, req *http.Request) {
	randOut := srv.rander.Int63n(int64(len(srv.responses["get"])))

	selected := srv.responses["get"][randOut]

	if srv.constantDelay != 0 {
		time.Sleep(time.Millisecond * time.Duration(srv.constantDelay))
	}

	if srv.randomDelay != 0 {
		randSleep := srv.rander.Int63n(int64(srv.randomDelay))
		time.Sleep(time.Millisecond * time.Duration(randSleep))
	}

	resp, err := json.Marshal(selected)
	if err != nil {
		fmt.Printf("error marshalling response: %s\n", err.Error())
	}

	if _, err := fmt.Fprint(w, string(resp)); err != nil {
		fmt.Printf("error sending response: %s\n", err.Error())
	}
}
