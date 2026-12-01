# WebScraper
This is a learning project for learning the programming language GO. WebScraper will be a Command-Line tool to help determine dead links in html web pages. Dead links are defined as a status code of 4xx-5xx.

This project idea came from @elliottminns with 4 other GO projects for learning here!
https://github.com/dreamsofcode-io/goprojects

## Future implementations
Since WebScraper is only for html web pages, WebScraper can expand to JavaScript pages in the future.

# Imports
- `fmt`
- `io`
- `net/http` (to make requests, in this case GET requests)
- `golang.org/x/net/html` (for parsing the body)



# Functions (so far)
`func urlResponse(url string) (*http.Response, error)` 
- is used to make a request and returns the `*http.Response` and an `error`

full function

```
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
```

**Details for `urlResponse`**

`if err != nil`
if an error is not nil (meaning there is an error) then we stop there and return nil for the reponse and return the error itself. Since there is an error, there is no response

`if 400 <= resp.StatusCode`
Since the project specifies that any status code that is 4xx-5xx is a dead link we can check the range with that condition. In GO, those status code are technically not errors so that is why we return the response and a custom error.

if neither of those are true we will just return the response and the err which in this case is nil

`func parseHTML(body io.Reader) ([]string, error)`
- will be used to parse the HTML to find the body and href link

```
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
```
**Details for `parseHTMLBody`**
`html.Parse()` reads the HTML content and builds the node tree. So `doc` will be in the structure of tree nodes.

if err from `html.Parse(body)` is not nil, then we have an error, return nil and the error.

Now into the parsing. We will Iterate over every tree node for HTML elements. If at any point the node contains a starting `<a>` element node. then that means the next thing we need to look for is `href` (`<a href="....."`). If the following attributes after `a` is an `href`, then we can append it to our links slice.

Once the loop finishes, we can return every link we have seen and return nil for the error.


`func main()`
- used to run the actual program

full function (for now)
```
func main() {
	url := "http://localhost:8080"

	resp, err := urlResponse(url)
	if err != nil {
		fmt.Println("Response Error: ", err)
		return
	}
	defer resp.Body.Close()

	links, err := parseHTMLBody(resp.Body)
	if err != nil {
		fmt.Println("Parse Error: ", err)
		return
	}

	fmt.Println("Links: ", links)
}
```

**Details for `main`**


For now, I wrote the code to test the current functions. Here is the current output

```
Server Status:  200 OK
Links:  [/about /nirvana https://youtube.com/@dreamsofcode]
```

### Next Step
Next to actually traverse the links, I will need to implement a web crawler. That way they can also run these functions to test whether the links we have and will gather, are dead or not.

# Design
After taking a look at the functions section. The goal is to have `urlResponse(url string) (*http.Response, error)` to be called for each crawler. That way we can use it to determine at what point(s) contain dead links.

# Useful Resources
https://pkg.go.dev/net/http#hdr-Clients_and_Transports

https://pkg.go.dev/golang.org/x/net/html

https://nelson.cloud/validate-http-status-codes-in-go-using-built-in-constants/

https://pkg.go.dev/github.com/paconte/gocrawler/crawler

#
This version of WebScraper is being developed by @lecol