package knowledge

import "testing"

func TestDescribeText(t *testing.T) {
	for input, want := range map[string]string{
		"# Cooling system\n## Fan control\n## Maintenance": "“Cooling system” includes sections on “Fan control” and “Maintenance”.",
		"# Battery replacement":                            "This document is about “Battery replacement”.",
		"# Cooling\nFans and motors. Cooling fans.":        "This document covers Cooling, Fans and motors.",
		"user@example.org\n```\ncode here\n```\nBatteries": "This document mentions Batteries.",
		"": "This file has too little descriptive text to identify a topic.",
	} {
		if got := DescribeText([]byte(input)); got != want {
			t.Errorf("%q got %q", input, got)
		}
	}
}
