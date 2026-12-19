package main

import (
	"fmt"
	"net/http"
	_ "html"
	"log"
	"sync"
	"io/ioutil"
)

func main() {
	println("server is running")
    log.Fatal(http.ListenAndServe(":80", new(serverHandler)))
}


type statistic struct {
	requests int
	santa_requests int
	qr_requests int
}

type serverHandler struct {
	stat statistic
	mu sync.Mutex
}

func (s *serverHandler) ServeHTTP(rw http.ResponseWriter , r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.stat.requests++

	switch r.URL.Path {
	case "/santa": {
		s.stat.santa_requests++

		rw.Write([]byte(santaHtml))
	}
	case "/qr": {
		s.stat.qr_requests++

		bytes, _ := ioutil.ReadFile("qr.png")
		rw.Write(bytes)
	}
	}

	fmt.Printf("there were connection to my server: requests(%d), santa_requests(%d), qr(%d)\n", s.stat.requests, s.stat.santa_requests, s.stat.qr_requests)
}
