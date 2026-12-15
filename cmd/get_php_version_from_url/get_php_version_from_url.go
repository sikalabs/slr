package get_php_version_from_url

import (
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"

	"github.com/sikalabs/slr/cmd/root"
	"github.com/spf13/cobra"
)

func init() {
	root.Cmd.AddCommand(Cmd)
}

var Cmd = &cobra.Command{
	Use:   "get-php-version-from-url <url>",
	Short: "Get PHP version from HTTP headers (X-Powered-By, Server) of given URL",
	Args:  cobra.ExactArgs(1),
	Run: func(c *cobra.Command, args []string) {
		version, err := getPhpVersionFromUrl(args[0])
		if err != nil {
			log.Fatalln(err)
		}
		fmt.Println(version)
	},
}

var phpVersionRegexp = regexp.MustCompile(`PHP/([0-9][0-9A-Za-z.\-+]*)`)

func phpVersionFromHeaders(h http.Header) string {
	for _, name := range []string{"X-Powered-By", "Server"} {
		for _, value := range h.Values(name) {
			if m := phpVersionRegexp.FindStringSubmatch(value); m != nil {
				return m[1]
			}
		}
	}
	return ""
}

func getPhpVersionFromUrl(url string) (string, error) {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "https://" + url
	}

	version := ""
	client := &http.Client{
		// Check headers of redirect responses too
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if version == "" && req.Response != nil {
				version = phpVersionFromHeaders(req.Response.Header)
			}
			if len(via) >= 10 {
				return fmt.Errorf("stopped after 10 redirects")
			}
			return nil
		},
	}

	resp, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if v := phpVersionFromHeaders(resp.Header); v != "" {
		return v, nil
	}
	if version != "" {
		return version, nil
	}
	return "", fmt.Errorf("PHP version not found in HTTP headers of %s", url)
}
