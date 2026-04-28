package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

type siteItem struct {
	ID               int      `json:"id"`
	Name             string   `json:"name"`
	URL              string   `json:"url"`
	IsUp             *bool    `json:"is_up"`
	LastResponseTime *float64 `json:"last_response_time"`
	Uptime24h        *float64 `json:"uptime_24h"`
}

type siteListResp struct {
	Sites []siteItem `json:"sites"`
}

func apiGet(path string, out interface{}) error {
	token := mustToken()
	req, err := http.NewRequest("GET", apiBase()+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("User-Agent", "valpero-cli/"+version)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 401 {
		fmt.Fprintf(os.Stderr, "%s✗  Invalid or expired API key. Run: valpero login --token=val_key_xxx%s\n", colorRed, colorReset)
		os.Exit(1)
	}
	if resp.StatusCode != 200 {
		return fmt.Errorf("API returned %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func cmdMonitors(_ []string) {
	var data siteListResp
	if err := apiGet("/sites", &data); err != nil {
		fmt.Fprintf(os.Stderr, "%s✗  %v%s\n", colorRed, err, colorReset)
		os.Exit(1)
	}

	if len(data.Sites) == 0 {
		fmt.Println("No monitors found. Add one at https://valpero.com/dashboard")
		return
	}

	// Column widths
	nameW := 20
	urlW  := 36
	for _, s := range data.Sites {
		name := displayName(s)
		if len(name) > nameW {
			nameW = len(name)
		}
		if len(s.URL) > urlW {
			urlW = len(s.URL)
		}
	}
	if nameW > 40 { nameW = 40 }
	if urlW  > 50 { urlW  = 50 }

	sep := strings.Repeat("─", nameW+urlW+28)
	fmt.Printf("\n  %s%-*s  %-*s  %-8s  %-8s  %-8s%s\n",
		colorBold, nameW, "NAME", urlW, "URL", "STATUS", "UPTIME", "LATENCY", colorReset)
	fmt.Println("  " + sep)

	for _, s := range data.Sites {
		status, statusColor := siteStatus(s)
		uptime := "—"
		if s.Uptime24h != nil {
			uptime = fmt.Sprintf("%.2f%%", *s.Uptime24h)
		}
		latency := "—"
		if s.LastResponseTime != nil && *s.LastResponseTime > 0 {
			latency = fmt.Sprintf("%dms", int(*s.LastResponseTime))
		}
		name := truncate(displayName(s), nameW)
		u := truncate(s.URL, urlW)
		fmt.Printf("  %-*s  %s%-*s%s  %s%-8s%s  %-8s  %s\n",
			nameW, name,
			colorMuted, urlW, u, colorReset,
			statusColor, status, colorReset,
			uptime,
			latency,
		)
	}
	fmt.Println("  " + sep)
	fmt.Printf("  %s%d monitor(s)%s\n\n", colorMuted, len(data.Sites), colorReset)
}

func cmdStatus(_ []string) {
	var data siteListResp
	if err := apiGet("/sites", &data); err != nil {
		fmt.Fprintf(os.Stderr, "%s✗  %v%s\n", colorRed, err, colorReset)
		os.Exit(1)
	}

	total := len(data.Sites)
	up, down, unknown := 0, 0, 0
	for _, s := range data.Sites {
		if s.IsUp == nil {
			unknown++
		} else if *s.IsUp {
			up++
		} else {
			down++
		}
	}

	fmt.Println()
	if down > 0 {
		fmt.Printf("  %s✗  %d down  •  %d up  •  %d total%s\n", colorRed, down, up, total, colorReset)
	} else if unknown > 0 {
		fmt.Printf("  %s●  %d up  •  %d pending  •  %d total%s\n", colorYellow, up, unknown, total, colorReset)
	} else {
		fmt.Printf("  %s✓  All systems operational  •  %d monitors%s\n", colorGreen, total, colorReset)
	}
	fmt.Println()

	for _, s := range data.Sites {
		if s.IsUp != nil && !*s.IsUp {
			fmt.Printf("  %s✗  %s  %s%s%s\n", colorRed, displayName(s), colorMuted, s.URL, colorReset)
		}
	}
	if down > 0 {
		fmt.Println()
	}
}

func siteStatus(s siteItem) (string, string) {
	if s.IsUp == nil {
		return "pending", colorYellow
	}
	if *s.IsUp {
		return "● up", colorGreen
	}
	return "✗ down", colorRed
}

func displayName(s siteItem) string {
	if s.Name != "" {
		return s.Name
	}
	return s.URL
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}
