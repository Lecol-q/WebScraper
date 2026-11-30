package main

import (
	"fmt"
	"io"
	"net/http"

	"golang.org/x/net/html"
)

// if the reponse is valid, we can then return and
// pass into a parser
func urlResponse(url string) (*http.Response, error) {
	resp, err := http.Get(url)

	// if http request fails
	if err != nil {
		fmt.Println("Error making request: ", err)
		return nil, err
	}

	// any 400 and 500 responses are invalid
	if 400 <= resp.StatusCode {
		fmt.Println("Server status: ", resp.Status)
		return resp, fmt.Errorf("dead link: %s returned %s", url, resp.Status)
	}

	fmt.Println("Server Status: ", resp.Status)
	return resp, err
}

func parseHTMLBody(body io.Reader) ([]string, error) {
	var links []string
	doc, err := html.Parse(body)
	if err != nil {
		return nil, err
	}

	// parsing
	for n := range doc.Descendants() {
		if n.Type == html.ElementNode && n.Data == "a" {
			// parse till we find the url (link)
			for _, attr := range n.Attr {
				// check whether this is an href attribute
				if attr.Key == "href" {
					// add it to links
					links = append(links, attr.Val)
				}
			}
		}
	}

	return links, nil
}

func main() {

}
