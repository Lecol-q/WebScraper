# WebScraper
This is a learning project for learning the programming language GO. WebScraper will be a Command-Line tool to help determine dead links in html web pages. Dead links are defined as a status code of 4xx-5xx.

## Future implementations
Since WebScraper is only for html web pages, WebScraper can expand to JavaScript pages in the future.

# Functions (so far)
`func urlResponse(url string) (*http.Response, error)` 
- is used to make a request and returns the `*http.Response` and an `error`

`func parseHTML(body io.Reader) ([]string, error)`
- will be used to parse the HTML to find the body and href link

# Design
After taking a look at the functions section. The goal is to have `urlResponse(url string) (*http.Response, error)` to be called for each crawler. That way we can use it to determine at what point(s) contain dead links.