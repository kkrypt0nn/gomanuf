package gomanuf

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ManufURL is the raw URL of the upstream manuf.txt file maintained at github.com/kkrypt0nn/manuf.
const ManufURL = "https://raw.githubusercontent.com/kkrypt0nn/manuf/refs/heads/main/manuf.txt"

type MacKey struct {
	Masked uint64
	CIDR   uint8
}

var (
	dataMu     sync.RWMutex
	data       map[MacKey]string
	manufURL   = ManufURL
	httpClient = &http.Client{Timeout: 30 * time.Second}
)

var macRegex, _ = regexp.Compile("^([0-9A-Fa-f]{2}[:-]){5}([0-9A-Fa-f]{2})$")

func init() {
	_, location, _, _ := runtime.Caller(0)
	file, err := os.ReadFile(path.Join(path.Dir(location), "manuf.txt"))
	if err != nil {
		panic(err)
	}
	data = parseManuf(string(file))
}

func parseManuf(content string) map[MacKey]string {
	entries := make(map[MacKey]string)
	lines := strings.Split(content, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], "\r")
		line = strings.ReplaceAll(line, "\t\t", "\t")
		fields := strings.Split(line, "\t")

		// Ignore the comments, empty lines, and malformed rows
		if line == "" || strings.HasPrefix(fields[0], "#") || len(fields) < 2 {
			continue
		}

		mac := fields[0]
		manuf := fields[1]

		if strings.Contains(mac, "/") {
			parts := strings.SplitN(mac, "/", 2)
			macPrefix := parts[0]

			cidrVal, err := strconv.ParseUint(parts[1], 10, 8)
			if err != nil {
				continue
			}
			cidr := uint8(cidrVal)

			if cidr == 28 || cidr == 36 {
				macVal, err := macToUint64(macPrefix)
				if err != nil {
					continue
				}

				masked := maskMac(macVal, cidr)
				entries[MacKey{Masked: masked, CIDR: cidr}] = manuf
			}
		} else {
			macVal, err := macToUint64(mac)
			if err != nil {
				continue
			}

			cidr := uint8(24)
			masked := maskMac(macVal, cidr)
			entries[MacKey{Masked: masked, CIDR: cidr}] = manuf
		}
	}
	return entries
}

func parseMacValue(mac string) (uint64, error) {
	newMac := strings.ReplaceAll(strings.ToUpper(mac), "-", ":")
	if !macRegex.MatchString(newMac) {
		return 0, fmt.Errorf("invalid MAC address")
	}
	macVal, err := macToUint64(newMac)
	if err != nil {
		return 0, fmt.Errorf("invalid MAC format")
	}
	return macVal, nil
}

func lookupInData(entries map[MacKey]string, macVal uint64) string {
	cidrs := []uint8{36, 28, 24}
	for _, cidr := range cidrs {
		masked := maskMac(macVal, cidr)
		if manuf, ok := entries[MacKey{Masked: masked, CIDR: cidr}]; ok {
			return manuf
		}
	}
	return "unknown"
}

func fetchManufData(ctx context.Context, url string) (map[MacKey]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code %d fetching manuf.txt", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return parseManuf(string(body)), nil
}

// Lookup will return the manufacturer of the given MAC address using the local manuf.txt data.
func Lookup(mac string) (string, error) {
	macVal, err := parseMacValue(mac)
	if err != nil {
		return "", err
	}

	dataMu.RLock()
	defer dataMu.RUnlock()
	return lookupInData(data, macVal), nil
}

// LookupOnline fetches the latest manuf.txt from ManufURL and returns the manufacturer of the given MAC address.
func LookupOnline(mac string) (string, error) {
	return LookupOnlineWithContext(context.Background(), mac)
}

// LookupOnlineWithContext fetches the latest manuf.txt from ManufURL using ctx and returns the manufacturer of the given MAC address.
func LookupOnlineWithContext(ctx context.Context, mac string) (string, error) {
	macVal, err := parseMacValue(mac)
	if err != nil {
		return "", err
	}

	entries, err := fetchManufData(ctx, manufURL)
	if err != nil {
		return "", err
	}

	return lookupInData(entries, macVal), nil
}

// Update refreshes the in-memory manufacturer table used by Lookup from ManufURL.
func Update() error {
	return UpdateWithContext(context.Background())
}

// UpdateWithContext refreshes the in-memory manufacturer table used by Lookup from ManufURL using ctx.
func UpdateWithContext(ctx context.Context) error {
	entries, err := fetchManufData(ctx, manufURL)
	if err != nil {
		return err
	}

	dataMu.Lock()
	data = entries
	dataMu.Unlock()
	return nil
}

// Deprecated: use Lookup instead.
func Search(mac string) (string, error) {
	return Lookup(mac)
}
