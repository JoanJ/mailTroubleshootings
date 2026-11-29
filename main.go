package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"strings"
)

type Result struct {
	Domain        string   `json:"domain"`
	SPF           []string `json:"spf,omitempty"`
	DMARC         []string `json:"dmarc,omitempty"`
	DKIM          []string `json:"dkim,omitempty"`
	SPFSuggestion string   `json:"spf_suggestion,omitempty"`
	Errors        []string `json:"errors,omitempty"`
}

type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }
func (s *stringList) Set(v string) error {
	for _, p := range strings.Split(v, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			*s = append(*s, p)
		}
	}
	return nil
}

func lookupTXT(name string) ([]string, error) {
	return net.LookupTXT(name)
}

func filterPrefix(records []string, prefixes ...string) []string {
	var out []string
	for _, r := range records {
		lr := strings.ToLower(strings.TrimSpace(r))
		for _, p := range prefixes {
			lp := strings.ToLower(p)
			if lr == lp || strings.HasPrefix(lr, lp+" ") || strings.HasPrefix(lr, lp+";") {
				out = append(out, r)
				break
			}
		}
	}
	return out
}

func suggestSPF(spf, include string) string {
	if spf == "" || include == "" {
		return ""
	}
	inc := "include:" + include
	if strings.Contains(strings.ToLower(spf), strings.ToLower(inc)) {
		return ""
	}
	trimmed := strings.TrimSpace(spf)
	lower := strings.ToLower(trimmed)
	if idx := strings.LastIndex(lower, " ~all"); idx >= 0 {
		return trimmed[:idx] + " " + inc + trimmed[idx:]
	}
	if idx := strings.LastIndex(lower, " -all"); idx >= 0 {
		return trimmed[:idx] + " " + inc + trimmed[idx:]
	}
	if idx := strings.LastIndex(lower, " ?all"); idx >= 0 {
		return trimmed[:idx] + " " + inc + trimmed[idx:]
	}
	if idx := strings.LastIndex(lower, " +all"); idx >= 0 {
		return trimmed[:idx] + " " + inc + trimmed[idx:]
	}
	return trimmed + " " + inc
}

func main() {
	domain := flag.String("domain", "", "Domain to inspect (required)")
	var selectors stringList
	flag.Var(&selectors, "dkim-selector", "DKIM selector (repeatable or comma-separated)")
	suggestInclude := flag.String("suggest-spf-include", "", "Optional SPF include to suggest if missing (e.g. _spf.example.com)")
	asJSON := flag.Bool("json", false, "Output JSON")
	flag.Parse()

	if strings.TrimSpace(*domain) == "" {
		fmt.Fprintln(os.Stderr, "error: -domain is required")
		flag.Usage()
		os.Exit(2)
	}

	res := Result{Domain: *domain}

	if records, err := lookupTXT(*domain); err != nil {
		res.Errors = append(res.Errors, fmt.Sprintf("spf lookup %s: %v", *domain, err))
	} else {
		res.SPF = filterPrefix(records, "v=spf1")
	}

	if records, err := lookupTXT("_dmarc." + *domain); err != nil {
		res.Errors = append(res.Errors, fmt.Sprintf("dmarc lookup _dmarc.%s: %v", *domain, err))
	} else {
		res.DMARC = filterPrefix(records, "v=DMARC1")
	}

	for _, sel := range selectors {
		name := sel + "._domainkey." + *domain
		records, err := lookupTXT(name)
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("dkim lookup %s: %v", name, err))
			continue
		}
		matches := filterPrefix(records, "v=DKIM1", "k=rsa")
		for _, m := range matches {
			res.DKIM = append(res.DKIM, sel+": "+m)
		}
	}

	if len(res.SPF) > 0 && *suggestInclude != "" {
		res.SPFSuggestion = suggestSPF(res.SPF[0], *suggestInclude)
	}

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(res); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}

	printList("SPF", res.SPF)
	printList("DMARC", res.DMARC)
	printList("DKIM", res.DKIM)
	if res.SPFSuggestion != "" {
		fmt.Println("SPF suggestion:", res.SPFSuggestion)
	}
	for _, e := range res.Errors {
		fmt.Fprintln(os.Stderr, "warning:", e)
	}
}

func printList(label string, items []string) {
	if len(items) == 0 {
		fmt.Printf("%s: (none)\n", label)
		return
	}
	for _, i := range items {
		fmt.Printf("%s: %s\n", label, i)
	}
}
