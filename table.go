package main

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	tablePadding = 2
	boldText     = "\033[1m"
	resetText    = "\033[0m"
)

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// tableColumnWidths returns the width of each column: the widest cell across the headers and
// every row set, plus padding. Passing several row sets lets separate tables share one layout.
func tableColumnWidths(headers []string, rowSets ...[][]string) []int {
	widths := make([]int, len(headers))
	for i, header := range headers {
		widths[i] = len(header)
	}

	for _, rows := range rowSets {
		for _, row := range rows {
			for i, cell := range row {
				widths[i] = max(widths[i], len(cell))
			}
		}
	}

	for i := range widths {
		widths[i] += tablePadding
	}

	return widths
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// fitCell pads s with spaces to width, or truncates it with an ellipsis when it is too long.
func fitCell(s string, width int) string {
	if len(s) > width {
		return s[:max(width-3, 0)] + strings.Repeat(".", min(3, width))
	}

	return s + strings.Repeat(" ", width-len(s))
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// printTable draws a box table with a bold header row. Every row must have one cell per header.
func printTable(headers []string, rows [][]string, widths []int) {
	printTableBorder("┌", "┬", "┐", widths)

	headerCells := make([]string, len(headers))
	for i, header := range headers {
		headerCells[i] = boldText + fitCell(header, widths[i]) + resetText
	}

	fmt.Println("│" + strings.Join(headerCells, "│") + "│")

	printTableBorder("├", "┼", "┤", widths)

	for _, row := range rows {
		cells := make([]string, len(row))
		for i, cell := range row {
			cells[i] = fitCell(cell, widths[i])
		}

		fmt.Println("│" + strings.Join(cells, "│") + "│")
	}

	printTableBorder("└", "┴", "┘", widths)
}

func printTableBorder(left, middle, right string, widths []int) {
	segments := make([]string, len(widths))
	for i, width := range widths {
		segments[i] = strings.Repeat("─", width)
	}

	fmt.Println(left + strings.Join(segments, middle) + right)
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
var ec2InstanceHeaders = []string{"Name", "Instance ID", "Host", "State", "Type", "Public IP", "Launch Time"}

func orPlaceholder(value, placeholder string) string {
	if value == "" {
		return placeholder
	}

	return value
}

func ec2InstanceTableRow(inst EC2Instance) []string {
	return []string{
		orPlaceholder(inst.Name, "(no name)"),
		inst.Instance,
		orPlaceholder(inst.Host, "(no host)"),
		orPlaceholder(inst.State, "(unknown)"),
		orPlaceholder(inst.InstanceType, "(unknown)"),
		orPlaceholder(inst.PublicIP, "(none)"),
		formatLaunchTime(inst.LaunchTime),
	}
}

// printEC2InstanceTable shows instances in a table, with a leading selection-number column when
// numbered is true.
func printEC2InstanceTable(instances []EC2Instance, numbered bool) {
	headers := ec2InstanceHeaders
	rows := make([][]string, 0, len(instances))

	for i, inst := range instances {
		row := ec2InstanceTableRow(inst)
		if numbered {
			row = append([]string{strconv.Itoa(i + 1)}, row...)
		}

		rows = append(rows, row)
	}

	if numbered {
		headers = append([]string{"#"}, headers...)
	}

	printTable(headers, rows, tableColumnWidths(headers, rows))
}

// - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -
// printProfileTables prints one table per profile under a bold "Profile:" heading. All tables share
// column widths so they line up.
func printProfileTables(headers []string, profileNames []string, rowsByProfile map[string][][]string) {
	rowSets := make([][][]string, 0, len(rowsByProfile))
	for _, rows := range rowsByProfile {
		rowSets = append(rowSets, rows)
	}

	widths := tableColumnWidths(headers, rowSets...)

	fmt.Println()

	for i, profileName := range profileNames {
		if i > 0 {
			fmt.Println()
		}

		fmt.Printf("%sProfile: %s%s\n", boldText, profileName, resetText)
		printTable(headers, rowsByProfile[profileName], widths)
	}

	fmt.Println()
}
