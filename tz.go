package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// tzName is the optional -tz override (an IANA zone name such as
// "Asia/Shanghai"). Empty means "follow the host".
var tzName string

// localZoneName is the IANA name resolved by the last reloadLocalZone call.
// Empty when the host zone has no IANA name (e.g. a bare /etc/localtime copy).
var localZoneName string

// reloadLocalZone refreshes time.Local from the host configuration.
//
// Go resolves time.Local once, when it is first used, and keeps it for the
// lifetime of the process. A long-running daemon therefore keeps the zone it
// saw at startup even after /etc/localtime or TZ changes, which makes the
// clock drift by whole hours. Reloading before each saver session keeps the
// displayed time in sync with the host without a restart.
func reloadLocalZone() {
	// 1. Explicit -tz flag.
	if tzName != "" {
		if loc, err := time.LoadLocation(tzName); err == nil {
			time.Local = loc
			localZoneName = tzName
			return
		} else {
			log.Printf("tz: cannot load %q: %v (keeping %s)", tzName, err, time.Local)
		}
	}
	// 2. An explicit TZ environment variable wins, as it does for libc.
	if env := os.Getenv("TZ"); env != "" {
		if loc, err := time.LoadLocation(env); err == nil {
			time.Local = loc
			localZoneName = env
			return
		}
	}
	// 3. Mirror /etc/localtime, which is what the rest of the system uses.
	data, err := os.ReadFile("/etc/localtime")
	if err != nil {
		return
	}
	loc, err := time.LoadLocationFromTZData("Local", data)
	if err != nil {
		return
	}
	time.Local = loc
	localZoneName = zoneNameFromHost()
}

// zoneNameFromHost recovers the IANA name for /etc/localtime, either from the
// zoneinfo symlink target or from /etc/timezone on Debian-style systems.
func zoneNameFromHost() string {
	if target, err := filepath.EvalSymlinks("/etc/localtime"); err == nil {
		const marker = "/zoneinfo/"
		if i := strings.Index(target, marker); i >= 0 {
			name := target[i+len(marker):]
			if name != "" && name != "UTC" {
				return name
			}
		}
	}
	if data, err := os.ReadFile("/etc/timezone"); err == nil {
		if name := strings.TrimSpace(string(data)); name != "" {
			return name
		}
	}
	return ""
}
