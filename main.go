package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"strings"
	"sync"
)

func main() {
	println("server is running")
	log.Fatal(http.ListenAndServe(":80", new(serverHandler)))
}

type statisticRequests struct {
	requests int
	santa    int
	qr       int
	load_qr  int
}

type statistic struct {
	requests statisticRequests
}

type serverHandler struct {
	stat statistic
	mu   sync.Mutex
}

func (s *serverHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.stat.requests.requests++

	switch r.URL.Path {
	case "/santa":
		{
			s.stat.requests.santa++
			rw.Write([]byte(santaHtml))
		}

	case "/qr":
		{
			s.stat.requests.qr++
			bytes, _ := ioutil.ReadFile("qr.png")
			rw.Write(bytes)
		}

	case "/load/qr":
		{
			s.stat.requests.load_qr++

			switch r.Method {
			case http.MethodGet:
				{
					rw.Write([]byte(loadQrHtml))
				}

			case http.MethodPost:
				{
					r.ParseMultipartForm(20 << 20)
					file, header, _ := r.FormFile("qr_img")
					contentType := header.Header.Get("Content-Type")     // "image/png"
					_, fileExtension, _ := strings.Cut(contentType, "/") // "png"
					data, _ := io.ReadAll(file)
					ioutil.WriteFile("qr."+fileExtension, data, 0644)
				}
			}
		}

	}

	fmt.Printf("there were connection to my server: requests(%d), santa(%d), qr(%d), load_qr(%d)\n", s.stat.requests.requests, s.stat.requests.santa, s.stat.requests.qr, s.stat.requests.load_qr)
}
