package html2pdf

import (
	"context"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"
)

type ServiceInterface interface {
	HTMLToPdf(html string) []byte
}

type HTML2PDF struct {
	chromeWebSocketURL string
}

func NewHTML2PDFService(chromeWebSocketURL string) *HTML2PDF {
	return &HTML2PDF{chromeWebSocketURL: chromeWebSocketURL}
}

func (c *HTML2PDF) HTMLToPdf(html string) []byte {
	allocatorContext, cancelAllocator := remote.NewAllocator(context.Background(), c.chromeWebSocketURL)
	defer cancelAllocator()

	ctx, cancel := chromedp.NewContext(allocatorContext)
	defer cancel()

	if err := chromedp.Do(ctx, chromedp.Navigate("about:blank")); err != nil {
		panic(err)
	}

	frameTree, err := chromedp.Call(ctx, page.GetFrameTree, cdp.Empty{})
	if err != nil {
		panic(err)
	}

	setDocument := chromedp.Action[chromedp.Void](func(ctx context.Context, target *chromedp.Target) (chromedp.Void, error) {
		_, err := cdp.Call(ctx, target, page.SetDocumentContent, page.SetDocumentContentParams{
			FrameID: frameTree.FrameTree.Frame.ID, HTML: html,
		})

		return chromedp.Void{}, err
	})

	_, err = chromedp.Run(ctx, chromedp.WaitEvent(page.LoadEventFired, nil, setDocument))
	if err != nil {
		panic(err)
	}

	data, err := chromedp.Run(ctx, chromedp.PrintToPDF())
	if err != nil {
		panic(err)
	}

	return data
}
