package cmd

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// AoC's automation guidelines ask for a User-Agent naming the tool and a way to reach
// its author. Set AOC_CONTACT (e.g. an email) to add a contact address.
func userAgent() string {
	ua := modulePath + " (aoc fetch)"
	if c := os.Getenv("AOC_CONTACT"); c != "" {
		ua += " contact: " + c
	}
	return ua
}

func newFetchCmd() *cobra.Command {
	var session string
	c := &cobra.Command{
		Use:   "fetch <day>",
		Short: "Download a day's puzzle input (needs your session cookie)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			day, err := parseDay(args[0])
			if err != nil {
				return err
			}
			if session == "" {
				session = os.Getenv("AOC_SESSION")
			}
			if session == "" {
				return errors.New("no session: pass --session or set AOC_SESSION")
			}
			root, err := repoRoot()
			if err != nil {
				return err
			}

			dest := filepath.Join(root, "internal", "input", "data", fmt.Sprintf("day%02d.txt", day))
			// Don't spend a request on an input we already have.
			if fi, err := os.Stat(dest); err == nil && fi.Size() > 0 {
				return fmt.Errorf("%s already has content; delete it to fetch again", dest)
			}

			body, err := fetchInput(day, session)
			if err != nil {
				return err
			}
			if err := os.WriteFile(dest, body, 0o644); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "wrote %d bytes to %s\n", len(body), dest)
			return nil
		},
	}
	c.Flags().StringVar(&session, "session", "", "adventofcode.com session cookie (default $AOC_SESSION)")
	return c
}

func fetchInput(day int, session string) ([]byte, error) {
	url := fmt.Sprintf("https://adventofcode.com/2026/day/%d/input", day)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent())
	req.AddCookie(&http.Cookie{Name: "session", Value: session})

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		msg := strings.TrimSpace(string(body))
		if len(msg) > 200 {
			msg = msg[:200] + "…"
		}
		return nil, fmt.Errorf("GET %s: %s: %s", url, resp.Status, msg)
	}
	return body, nil
}

func init() { rootCmd.AddCommand(newFetchCmd()) }
