// Copyright 2026
// license that can be found in the LICENSE file.

package firewall

import (
	"fmt"
	"strings"
)

const (
	chainRouteOutput     = "netpacket_route_output"
	chainRoutePrerouting = "netpacket_route_prerouting"
	chainFilterInput     = "netpacket_filter_input"
	chainFilterOutput    = "netpacket_filter_output"
	chainFilterPreroute  = "netpacket_filter_prerouting"
)

type chainSpec struct {
	name      string
	chainType string
	hook      string
	priority  string
}

var allManagedChains = []chainSpec{
	{name: chainRouteOutput, chainType: "route", hook: "output", priority: "mangle"},
	{name: chainRoutePrerouting, chainType: "filter", hook: "prerouting", priority: "mangle"},
	{name: chainFilterInput, chainType: "filter", hook: "input", priority: "filter"},
	{name: chainFilterOutput, chainType: "filter", hook: "output", priority: "filter"},
	{name: chainFilterPreroute, chainType: "filter", hook: "prerouting", priority: "filter"},
}

type renderedRuleLine struct {
	chain string
	expr  string
}

func ruleComment(ruleName string) string {
	return fmt.Sprintf("netpacket:rule:%s", ruleName)
}

func renderBaseTableScaffold(tableName string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "table inet %s {\n", tableName)
	for _, ch := range allManagedChains {
		fmt.Fprintf(&b, "\tchain %s {\n", ch.name)
		fmt.Fprintf(&b, "\t\ttype %s hook %s priority %s; policy accept;\n", ch.chainType, ch.hook, ch.priority)
		b.WriteString("\t}\n")
	}
	b.WriteString("}\n")

	return b.String()
}

func renderSetFile(tableName, setName string, family IPFamily, elements []string) string {
	var b strings.Builder
	b.WriteString("# Managed by netpacket host/firewall. Do not edit manually.\n")
	fmt.Fprintf(&b, "table inet %s {\n", tableName)
	fmt.Fprintf(&b, "\tset %s {\n", setName)
	fmt.Fprintf(&b, "\t\ttype %s\n", family.String())
	b.WriteString("\t\tflags interval\n")
	b.WriteString("\t\tauto-merge\n")
	b.WriteString("\t}\n")
	b.WriteString("}\n")
	fmt.Fprintf(&b, "flush set inet %s %s\n", tableName, setName)

	if len(elements) > 0 {
		fmt.Fprintf(&b, "add element inet %s %s {\n", tableName, setName)
		for i, el := range elements {
			if i < len(elements)-1 {
				fmt.Fprintf(&b, "\t%s,\n", el)
			} else {
				fmt.Fprintf(&b, "\t%s\n", el)
			}
		}
		b.WriteString("}\n")
	}

	return b.String()
}

func renderDeleteSetScript(tableName, setName string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "table inet %s {\n", tableName)
	fmt.Fprintf(&b, "\tset %s {\n", setName)
	b.WriteString("\t\ttype ipv4_addr\n")
	b.WriteString("\t\tflags interval\n")
	b.WriteString("\t}\n")
	b.WriteString("}\n")
	fmt.Fprintf(&b, "delete set inet %s %s\n", tableName, setName)

	return b.String()
}

func buildDestRuleLines(rule DestRule) []renderedRuleLine {
	addrMatch := familyAddrPrefix(rule.Family) + " daddr"
	verdict := fmt.Sprintf("meta mark set 0x%x", rule.FWMark)
	comment := ruleComment(rule.Name)

	var chains []string
	switch rule.EffectiveDirection() {
	case DirectionEgress:
		chains = []string{chainRouteOutput}
	case DirectionIngress:
		chains = []string{chainRoutePrerouting}
	case DirectionBoth:
		chains = []string{chainRouteOutput, chainRoutePrerouting}
	}

	out := make([]renderedRuleLine, 0, len(chains))
	for _, ch := range chains {
		out = append(out, renderedRuleLine{
			chain: ch,
			expr:  fmt.Sprintf("%s @%s %s comment %q", addrMatch, rule.SetName, verdict, comment),
		})
	}

	return out
}

func buildSrcRuleLines(rule SrcRule) []renderedRuleLine {
	addrMatch := familyAddrPrefix(rule.Family) + " saddr"
	comment := ruleComment(rule.Name)

	var verdict string
	var chains []string

	switch rule.Action {
	case ActionDrop:
		verdict = "drop"
		switch rule.EffectiveDirection() {
		case DirectionIngress:
			chains = []string{chainFilterInput, chainFilterPreroute}
		case DirectionEgress:
			chains = []string{chainFilterOutput}
		case DirectionBoth:
			chains = []string{chainFilterInput, chainFilterPreroute, chainFilterOutput}
		}
	case ActionMark:
		verdict = fmt.Sprintf("meta mark set 0x%x", rule.FWMark)
		switch rule.EffectiveDirection() {
		case DirectionIngress:
			chains = []string{chainRoutePrerouting}
		case DirectionEgress:
			chains = []string{chainRouteOutput}
		case DirectionBoth:
			chains = []string{chainRoutePrerouting, chainRouteOutput}
		}
	}

	out := make([]renderedRuleLine, 0, len(chains))
	for _, ch := range chains {
		out = append(out, renderedRuleLine{
			chain: ch,
			expr:  fmt.Sprintf("%s @%s %s comment %q", addrMatch, rule.SetName, verdict, comment),
		})
	}

	return out
}

func renderRuleFile(tableName, ruleName string, lines []renderedRuleLine) string {
	var b strings.Builder
	b.WriteString("# Managed by netpacket host/firewall. Do not edit manually.\n")
	fmt.Fprintf(&b, "table inet %s {\n", tableName)
	for _, ch := range allManagedChains {
		fmt.Fprintf(&b, "\tchain %s {\n", ch.name)
		fmt.Fprintf(&b, "\t\ttype %s hook %s priority %s; policy accept;\n", ch.chainType, ch.hook, ch.priority)
		b.WriteString("\t}\n")
	}
	b.WriteString("}\n")

	for _, l := range lines {
		fmt.Fprintf(&b, "add rule inet %s %s %s\n", tableName, l.chain, l.expr)
	}

	_ = ruleName
	return b.String()
}

func renderPersistentRootFile(tableName, persistDir string) string {
	var b strings.Builder
	b.WriteString("# Managed by netpacket host/firewall. Do not edit manually.\n")
	b.WriteString(renderBaseTableScaffold(tableName))
	fmt.Fprintf(&b, "include %q\n", persistDir+"/sets/*.nft")
	fmt.Fprintf(&b, "include %q\n", persistDir+"/rules/*.nft")

	return b.String()
}

func familyAddrPrefix(f IPFamily) string {
	if f == IPFamilyV6 {
		return "ip6"
	}

	return "ip"
}
