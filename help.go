package zoomi

import (
	"fmt"
)

func PrintHelp() {
	PrintBanner()
	PrintVersionInfo()
	fmt.Printf(`
USAGE:
    zoomi [COMMAND] [FLAGS]

COMMANDS:
    search       search for network assets

FLAGS:
    -auth        authenticate with ZoomEye API
    -info        show user information and subscription details
    -silent      show only results
    -h, -help    show this help message
`)
}

func PrintSearchHelp() {
	PrintBanner()
	PrintVersionInfo()
	fmt.Printf(`
USAGE:
    zoomi search [FLAGS]

ASSET SEARCH:
    -q, -query   search query (required)
    -p, -page    page number (default: 1)
    -s, -size    page size (default: 10, max: 10000)
    -f, -fields  fields to return (default: ip,port,domain,update_time)
    -t, -type    data type: v4, v6, web (default: v4)
    -facets      statistical items (country,port,service,etc.)
    -cache       ignore cache (Business plan+)
    -table       show results in table format
    -iponly      show only IP addresses (no ports)
    -h, -help    show this help message
`)
}