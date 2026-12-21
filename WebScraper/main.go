package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sync"

	"golang.org/x/net/html"
)

type Crawler struct {
	mu        sync.Mutex
	pending   int
	visited   map[string]bool
	deadlinks []string
}

// if the reponse is valid, we can then return and
// pass into a parser
func urlResponse(url string) (*http.Response, error) {
	resp, err := http.Get(url)

	// if http request fails
	if err != nil {
		fmt.Println("Error making request: ", err)
		return nil, err
	}

	fmt.Println("Server Status: ", resp.Status)
	fmt.Println("URL: ", url)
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

// this function will be used to handle concurrent tasks.
// this will mainly be used to do the bfs from now on.
func worker(c *Crawler, channel chan string, wg *sync.WaitGroup, baseURL *url.URL) ([]string, error) {
	defer wg.Done()

	for task := range channel {
		// check url response
		resp, err := urlResponse(task)

		if err != nil {
			fmt.Println("Invalid URL")
			c.deadlinks = append(c.deadlinks, task)
			continue
		}

		currentURL, err := url.Parse(task)

		if err != nil {
			fmt.Println("Invalid URL")
			continue
		}

		// any 400 and 500 responses are invalid
		// build a deadlinks set
		if 400 <= resp.StatusCode {
			c.deadlinks = append(c.deadlinks, currentURL.String())
			fmt.Println("Found a deadlink: ", currentURL)

			resp.Body.Close()
			continue
		}

		// parse HTML
		links, err := parseHTMLBody(resp.Body)
		resp.Body.Close()
		if err != nil {
			return c.deadlinks, err
		}

		for i := 0; i < len(links); i++ {
			resolvedURL, err := currentURL.Parse(links[i])
			if err != nil {
				c.deadlinks = append(c.deadlinks, links[i])
				continue
			}

			// check if url has been visited
			c.mu.Lock()
			if c.visited[resolvedURL.String()] != true {
				c.visited[resolvedURL.String()] = true
				c.mu.Unlock()
			} else {
				c.mu.Unlock()
				continue
			}

			// determine if url is external
			if resolvedURL.Hostname() == baseURL.Hostname() {
				channel <- resolvedURL.String()
			} else {
				err := checkExternalLink(resolvedURL.String())
				if err != nil {
					c.mu.Lock()
					c.deadlinks = append(c.deadlinks, resolvedURL.String())
					c.mu.Unlock()
					continue
				}
			}
		}
	}
	return c.deadlinks, nil
}

// use this function to start and manage workers
func crawl(startURL string) ([]string, error) {
	crawler := &Crawler{
		pending:   1,
		visited:   make(map[string]bool),
		deadlinks: make([]string, 0),
	}

	// getting baseURL for reference
	baseURL, err := url.Parse(startURL)

	if err != nil {
		crawler.deadlinks = append(crawler.deadlinks, baseURL.String())
		return crawler.deadlinks, err
	}

	// mutex, waitgroup, & channel
	wg := new(sync.WaitGroup)
	channel := make(chan string)

	// start workers (configure later in arguments)
	go worker(crawler, channel, wg, baseURL)
	go worker(crawler, channel, wg, baseURL)
	go worker(crawler, channel, wg, baseURL)

	// pass urls into channel
	crawler.pending += 1
	crawler.visited[startURL] = true
	channel <- startURL

	// determine if jobs are workers/jobs are completed
	for len(channel) == 0 && crawler.pending != 0 {
		wg.Wait()

	}

	// return
	return crawler.deadlinks, nil
}

func checkExternalLink(link string) error {
	resp, err := urlResponse(link)
	if err != nil {
		return err
	}

	if 400 <= resp.StatusCode {
		defer resp.Body.Close()
		return fmt.Errorf("external link returned status: %s", resp.Status)
	}

	defer resp.Body.Close()
	return nil
}

func main() {
	// webscrape crawl -url https://youtube.com
	// webscrape help
	fmt.Println("Welcome to WebScrape!\n To display commands do './crawler help'\n")

	if len(os.Args) < 2 {
		fmt.Print("usage: crawler command -flag value")
		os.Exit(1)
	}

	programName := os.Args[0]
	fmt.Println(programName)

	switch os.Args[1] {
	case "check":
		urlFlag := flag.NewFlagSet("url", flag.ExitOnError)
		url := urlFlag.String("url", "", "Set a URL to check its response")
		urlFlag.Parse(os.Args[2:])
		urlResponse(*url)

	case "crawl":
		urlFlag := flag.NewFlagSet("url", flag.ExitOnError)
		url := urlFlag.String("url", "", "Set a URL to begin")
		urlFlag.Parse(os.Args[2:])
		crawl(*url)

	case "help":
		fmt.Println("to run a command please follow this format")
		fmt.Println("./crawler command -flag value")
		fmt.Println("Known commands")
		fmt.Println("********************")
		fmt.Println("- check: Use this command to check a URL's response\n ./crawler check -url https://youtube.com\n")
		fmt.Println("- crawl: Use this command to find deadlinks\n./crawler crawl -url https://youtube.com\n")
		fmt.Println("- help: Use this command to find commands and use cases\n./crawler help\n")

	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		os.Exit(1)
	}
}
