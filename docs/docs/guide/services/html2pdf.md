# HTML2PDF service
HTML2PDF service provides a generating pdf function from html code using Chrome headless.

First you need these in your app config:
```yaml
chrome_headless:
  web_socket_url: ENV[CHROME_HEADLESS_WEB_SOCKET_URL]
```
Register the service into your `main.go` file:

```go
registry.ServiceProviderHTML2PDF()
```

Access the service:
```go
service.DI().HTML2PDFService()
```
Using `HTMLToPdf()` function to generate PDF from html:
```go
pdfBytes := html2pdfService.HTMLToPdf("<html><p>Hi!</p></html>")
```

Recommended docker file for Chrome headless:
```
https://hub.docker.com/r/chromedp/headless-shell/
```

The service uses the typed chromedp API and connects to the configured remote
Chrome instance. Keep the remote Chrome/headless-shell version current when
upgrading chromedp. The HTML load event is awaited before printing.
