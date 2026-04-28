package main

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

func cmdCheck(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: valpero check <url> [url...]")
		os.Exit(1)
	}

	hasError := false
	for i, raw := range args {
		if i > 0 {
			fmt.Println()
		}
		if !checkURL(raw) {
			hasError = true
		}
	}
	if hasError {
		os.Exit(1)
	}
}

func checkURL(raw string) bool {
	// Normalise — add https:// if no scheme
	if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		raw = "https://" + raw
	}

	u, err := url.Parse(raw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s  parse error: %v\n", raw, err)
		return false
	}

	fmt.Printf("  Checking %s%s%s\n", colorCyan, raw, colorReset)
	fmt.Println("  " + strings.Repeat("─", 56))

	ok := true

	// ── HTTP check ────────────────────────────────────────────
	client := &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	start := time.Now()
	resp, err := client.Get(raw)
	latency := time.Since(start)

	if err != nil {
		printRow("HTTP", colorRed+"✗  "+stripScheme(err.Error())+colorReset)
		ok = false
	} else {
		defer resp.Body.Close()
		statusColor := colorGreen
		if resp.StatusCode >= 400 {
			statusColor = colorRed
			ok = false
		} else if resp.StatusCode >= 300 {
			statusColor = colorYellow
		}
		printRow("Status", fmt.Sprintf("%s%d %s%s", statusColor, resp.StatusCode, http.StatusText(resp.StatusCode), colorReset))
		printRow("Latency", latencyStr(latency))

		// Redirects
		finalURL := resp.Request.URL.String()
		if finalURL != raw {
			printRow("Redirect", colorYellow+"→  "+finalURL+colorReset)
		} else {
			printRow("Redirect", colorGreen+"none"+colorReset)
		}

		// Server header
		if srv := resp.Header.Get("Server"); srv != "" {
			printRow("Server", colorMuted+srv+colorReset)
		}
	}

	// ── SSL check ─────────────────────────────────────────────
	if u.Scheme == "https" {
		host := u.Hostname()
		port := u.Port()
		if port == "" {
			port = "443"
		}

		tlsCfg := &tls.Config{ServerName: host}
		conn, tlsErr := tls.DialWithDialer(
			&net.Dialer{Timeout: 8 * time.Second},
			"tcp", host+":"+port, tlsCfg,
		)
		if tlsErr != nil {
			printRow("SSL", colorRed+"✗  "+tlsErr.Error()+colorReset)
			ok = false
		} else {
			conn.Close()
			certs := conn.ConnectionState().PeerCertificates
			if len(certs) > 0 {
				cert := certs[0]
				expiry := cert.NotAfter
				daysLeft := int(time.Until(expiry).Hours() / 24)
				expiryStr := expiry.Format("2006-01-02")

				sslColor := colorGreen
				sslIcon := "✓  valid"
				if daysLeft < 0 {
					sslColor = colorRed
					sslIcon = "✗  expired"
					ok = false
				} else if daysLeft < 14 {
					sslColor = colorRed
					sslIcon = "⚠  expiring soon"
					ok = false
				} else if daysLeft < 30 {
					sslColor = colorYellow
					sslIcon = "⚠  expires soon"
				}
				printRow("SSL", fmt.Sprintf("%s%s%s  •  %s  (%d days)",
					sslColor, sslIcon, colorReset, expiryStr, daysLeft))
			}
		}
	}

	// ── Summary ───────────────────────────────────────────────
	fmt.Println("  " + strings.Repeat("─", 56))
	if ok {
		fmt.Printf("  %s✓  All checks passed%s\n", colorGreen, colorReset)
	} else {
		fmt.Printf("  %s✗  Some checks failed%s\n", colorRed, colorReset)
	}

	return ok
}

func printRow(label, value string) {
	fmt.Printf("  %-12s%s\n", colorMuted+label+colorReset, value)
}

func latencyStr(d time.Duration) string {
	ms := d.Milliseconds()
	color := colorGreen
	if ms > 1000 {
		color = colorRed
	} else if ms > 500 {
		color = colorYellow
	}
	return fmt.Sprintf("%s%d ms%s", color, ms, colorReset)
}

func stripScheme(s string) string {
	if idx := strings.Index(s, ": "); idx != -1 {
		return s[idx+2:]
	}
	return s
}
