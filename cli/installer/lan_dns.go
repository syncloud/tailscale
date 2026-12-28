package installer

import (
	"bufio"
	"net/netip"
	"os"
	"regexp"
	"slices"
	"strings"
)

var domainPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$`)

type LanDns struct {
	Domains     []string
	Nameservers []string
}

func ReadLanDns(resolvConf string, deviceDomain string) (LanDns, error) {
	file, err := os.Open(resolvConf)
	if os.IsNotExist(err) {
		return LanDns{}, nil
	}
	if err != nil {
		return LanDns{}, err
	}
	defer file.Close()
	dns := LanDns{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "domain", "search":
			for _, domain := range fields[1:] {
				domain = strings.TrimSuffix(strings.ToLower(domain), ".")
				if domain == deviceDomain || !domainPattern.MatchString(domain) || slices.Contains(dns.Domains, domain) {
					continue
				}
				dns.Domains = append(dns.Domains, domain)
			}
		case "nameserver":
			ip, err := netip.ParseAddr(fields[1])
			if err != nil || !ip.Is4() || !ip.IsPrivate() || slices.Contains(dns.Nameservers, ip.String()) {
				continue
			}
			dns.Nameservers = append(dns.Nameservers, ip.String())
		}
	}
	if err := scanner.Err(); err != nil {
		return LanDns{}, err
	}
	if len(dns.Nameservers) == 0 || len(dns.Domains) == 0 {
		return LanDns{}, nil
	}
	return dns, nil
}
