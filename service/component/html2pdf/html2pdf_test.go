package html2pdf

import (
	"bufio"
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestHTMLToPDFWithIsolatedRemoteChrome(t *testing.T) {
	if os.Getenv("HITRIX_TEST_CHROME") != "1" {
		t.Skip("set HITRIX_TEST_CHROME=1 to run the isolated headless Chrome integration test")
	}

	executable := ""

	for _, candidate := range []string{"google-chrome", "chromium", "chromium-browser",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"} {
		if resolved, err := exec.LookPath(candidate); err == nil {
			executable = resolved

			break
		}
	}

	require.NotEmpty(t, executable, "Chrome is required for this integration test")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	//nolint:gosec // This opt-in test selects Chrome only from the fixed local executable list above.
	command := exec.CommandContext(ctx, executable, "--headless=new", "--remote-debugging-port=0",
		"--user-data-dir="+t.TempDir(), "--no-first-run", "--no-default-browser-check", "about:blank")
	stderr, err := command.StderrPipe()
	require.NoError(t, err)
	require.NoError(t, command.Start())
	t.Cleanup(func() { cancel(); _ = command.Wait() })

	addresses := make(chan string, 1)

	go func() {
		scanner := bufio.NewScanner(stderr)

		sent := false
		for scanner.Scan() {
			if address, ok := strings.CutPrefix(scanner.Text(), "DevTools listening on "); ok && !sent {
				addresses <- address

				sent = true
			}
		}
	}()

	var address string
	select {
	case address = <-addresses:
	case <-ctx.Done():
		t.Fatal("Chrome did not expose a debugging endpoint")
	}

	service := NewHTML2PDFService(address)

	for _, html := range []string{"<html><body><h1>First PDF</h1></body></html>",
		"<html><body><h1>Втори документ</h1></body></html>"} {
		var data []byte

		require.NotPanics(t, func() { data = service.HTMLToPdf(html) })
		require.True(t, bytes.HasPrefix(data, []byte("%PDF-")))
		require.Greater(t, len(data), 1000)
	}
}
