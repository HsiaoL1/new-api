// Command seedance-rates prints PostgreSQL for the six SDReel pilot model aliases.
// Pass the site's current usd_exchange_rate. Regenerate when that rate changes.
package main

import (
	"flag"
	"fmt"
	"math"
	"strings"
)

type pair [2]float64 // with and without video input
type plan struct{ standard, hd, uhd pair }

var standard25 = plan{pair{42, 70}, pair{46, 77}, pair{19, 31}}
var plans = map[string]plan{
	"2.0":       {pair{28, 46}, pair{31, 51}, pair{16, 26}},
	"2.0-fast":  {standard: pair{22, 37}},
	"2.0-mini":  {standard: pair{14, 23}},
	"2.5":       standard25,
	"2.5-flash": {standard: pair{28, 46}},
	"2.6":       standard25,
}

func expression(p plan, rate float64) string {
	var parts []string
	for i, r := range []pair{p.uhd, p.hd, p.standard, p.standard} {
		if r[0] == 0 {
			continue
		}
		size := []string{"4k", "1080p", "480p", "720p"}[i]
		for j, kind := range []string{"video", "none"} {
			term := fmt.Sprintf(`tier("%s·%s", u("tokens") * %.12f / 1000000)`, size, kind, r[j]*0.95/rate)
			if i != 3 || j != 1 {
				term = fmt.Sprintf(`u("resolution") == "%s" && u("video_input") == "%s" ? %s`, size, kind, term)
			}
			parts = append(parts, term)
		}
	}
	return strings.Join(parts, " : ")
}

func main() {
	rate := flag.Float64("rate", 0, "CNY per USD")
	flag.Parse()
	if *rate <= 0 || math.IsNaN(*rate) || math.IsInf(*rate, 0) {
		panic("positive exchange rate required")
	}
	fmt.Println("BEGIN;")
	for version, p := range plans {
		model := "doubao-seedance-" + version
		for key, value := range map[string]string{"billing_setting.billing_mode": "tiered_expr", "billing_setting.billing_expr": expression(p, *rate)} {
			fmt.Printf("INSERT INTO options(key,value) VALUES ('%s',jsonb_build_object('%s'::text,'%s'::text)::text) ON CONFLICT(key) DO UPDATE SET value=(options.value::jsonb || excluded.value::jsonb)::text;\n", key, model, value)
		}
		fmt.Printf("UPDATE options SET value=(value::jsonb - '%s')::text WHERE key='ModelPrice';\n", model)
	}
	fmt.Println("COMMIT;")
}
