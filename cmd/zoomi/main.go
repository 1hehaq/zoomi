package main

import (
	"os"
	"strconv"
	"zoomi"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		zoomi.PrintHelp()
		return
	}

	switch args[0] {
	case "-h", "-help":
		zoomi.PrintHelp()
	case "-auth":
		zoomi.Authenticate()
	case "-info":
		zoomi.ShowUserInfo()
	case "search":
		handleAssetSearch(args[1:])
	default:
		zoomi.PrintHelp()
	}
}

func handleAssetSearch(args []string) {
	var query string
	page := 1
	pageSize := 10
	fields := "ip,port,domain,update_time"
	subType := "v4"
	facets := ""
	ignoreCache := false
	useTable := false
	ipOnly := false
	silent := false

	for _, arg := range args {
		if arg == "-h" || arg == "-help" {
			zoomi.PrintSearchHelp()
			return
		}
		if arg == "-silent" {
			silent = true
		}
	}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "-q", "-query":
			if i+1 < len(args) {
				query = args[i+1]
				i++
			}
		case "-p", "-page":
			if i+1 < len(args) {
				if p, err := strconv.Atoi(args[i+1]); err == nil {
					page = p
				}
				i++
			}
		case "-s", "-size":
			if i+1 < len(args) {
				if s, err := strconv.Atoi(args[i+1]); err == nil {
					pageSize = s
				}
				i++
			}
		case "-f", "-fields":
			if i+1 < len(args) {
				fields = args[i+1]
				i++
			}
		case "-t", "-type":
			if i+1 < len(args) {
				subType = args[i+1]
				i++
			}
		case "-facets":
			if i+1 < len(args) {
				facets = args[i+1]
				i++
			}
		case "-cache":
			ignoreCache = true
		case "-table":
			useTable = true
		case "-iponly":
			ipOnly = true
		}
	}

	if query == "" {
		zoomi.PrintSearchHelp()
		return
	}

	if !silent {
		zoomi.PrintBanner()
		zoomi.PrintVersionInfo()
	}

	if !silent {
		configPath, err := zoomi.GetConfigInfo()
		if err == nil {
			zoomi.LogDEB("Loading configuration from %s", configPath)
		}

		searchInfo := zoomi.GetSearchInfo(query)
		zoomi.LogINF(searchInfo)
	}

	if err := zoomi.SearchAssets(query, page, pageSize, fields, subType, facets, ignoreCache, useTable, ipOnly); err != nil {
		zoomi.LogERR("asset search failed: %v", err)
	}
}