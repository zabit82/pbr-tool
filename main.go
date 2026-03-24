//go:build linux

// Package main implements a policy-based routing (PBR) tool for Linux.
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"text/tabwriter"

	"github.com/vishvananda/netlink"
)

func main() {
	// CLI Flag Setup
	gwPtr := flag.String("gw", "", "Gateway IP address")
	srcPtr := flag.String("src", "", "Source IP or CIDR")
	dstPtr := flag.String("dst", "", "Destination IP or CIDR")
	tableID := flag.Int("table", 200, "Routing table ID (default 200)")
	deleteOp := flag.Bool("d", false, "Delete the specified rule and route")
	listOp := flag.Bool("l", false, "List current PBR rules")

	// Custom Help Message
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: sudo ./pbr-tool [options]\n\nOptions:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n  sudo ./pbr-tool -src 192.168.1.50 -gw 10.0.0.1\n  sudo ./pbr-tool -dst 8.8.8.8 -gw 10.0.0.1\n  sudo ./pbr-tool -l\n")
	}

	flag.Parse()

	// List Mode
	if *listOp {
		listPBRRules(*tableID)
		return
	}

	// Validation for Add/Delete
	if *gwPtr == "" || (*srcPtr == "" && *dstPtr == "") {
		fmt.Println("Error: You must specify a gateway (-gw) and at least one criteria (-src or -dst).")
		fmt.Println("Run with -h for help.")
		os.Exit(1)
	}

	gw := net.ParseIP(*gwPtr)
	srcNet := parseCIDR(*srcPtr)
	dstNet := parseCIDR(*dstPtr)

	if *deleteOp {
		managePBR(false, srcNet, dstNet, gw, *tableID)
	} else {
		managePBR(true, srcNet, dstNet, gw, *tableID)
	}
}

// parseCIDR handles both single IPs and CIDR notations
func parseCIDR(s string) *net.IPNet {
	if s == "" {
		return nil
	}
	_, ipnet, err := net.ParseCIDR(s)
	if err == nil {
		return ipnet
	}
	ip := net.ParseIP(s)
	if ip != nil {
		mask := net.CIDRMask(32, 32)
		if ip.To4() == nil {
			mask = net.CIDRMask(128, 128)
		}
		return &net.IPNet{IP: ip, Mask: mask}
	}
	return nil
}

// managePBR handles adding or removing routes and rules
func managePBR(add bool, src, dst *net.IPNet, gw net.IP, table int) {
	// 1. Route Management
	route := &netlink.Route{
		Table: table,
		Dst:   nil, // Default route
		Gw:    gw,
	}

	var err error
	if add {
		err = netlink.RouteReplace(route)
	} else {
		err = netlink.RouteDel(route)
	}

	if err != nil && add {
		log.Fatalf("Route operation failed: %v", err)
	}

	// 2. Rule Management (ip rule)
	rule := netlink.NewRule()
	rule.Table = table
	rule.Priority = 1000
	rule.Src = src
	rule.Dst = dst

	if add {
		err = netlink.RuleAdd(rule)
	} else {
		err = netlink.RuleDel(rule)
	}

	if err != nil {
		log.Printf("Warning: Rule operation encountered an error: %v", err)
	} else {
		if add {
			fmt.Printf("✅ Success: Traffic (Src: %v, Dst: %v) routed via %s (table %d)\n", src, dst, gw, table)
		} else {
			fmt.Println("✅ Success: Rule and route removed.")
		}
	}
}

// listPBRRules displays current PBR settings in a table format
func listPBRRules(_ int) {
	rules, err := netlink.RuleList(netlink.FAMILY_V4)
	if err != nil {
		log.Fatalf("Failed to fetch rules: %v", err)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	if _, err := fmt.Fprintln(w, "PRIORITY\tSOURCE\tDESTINATION\tTABLE\tGATEWAY"); err != nil {
		log.Printf("Warning: failed to write header: %v", err)
	}

	found := false
	for _, r := range rules {
		// Filter for custom tables (ignoring local/main/default by default)
		if r.Table > 0 && r.Table < 253 {
			found = true
			gateway := getTableGateway(r.Table)

			srcStr := "any"
			if r.Src != nil {
				srcStr = r.Src.String()
			}
			dstStr := "any"
			if r.Dst != nil {
				dstStr = r.Dst.String()
			}

			if _, err := fmt.Fprintf(w, "%d\t%s\t%s\t%d\t%s\n", r.Priority, srcStr, dstStr, r.Table, gateway); err != nil {
				log.Printf("Warning: failed to write rule: %v", err)
			}
		}
	}

	if !found {
		fmt.Println("No active PBR rules found.")
	} else {
		if err := w.Flush(); err != nil {
			log.Printf("Warning: failed to flush output: %v", err)
		}
	}
}

// getTableGateway finds the default gateway for a specific routing table
func getTableGateway(table int) string {
	filter := &netlink.Route{Table: table}
	routes, err := netlink.RouteListFiltered(netlink.FAMILY_V4, filter, netlink.RT_FILTER_TABLE)
	if err != nil || len(routes) == 0 {
		return "-"
	}
	for _, r := range routes {
		if r.Dst == nil && r.Gw != nil {
			return r.Gw.String()
		}
	}
	return "none"
}
