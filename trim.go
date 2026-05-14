package main

import "strings"

func TrimArtRows(rows []string) []string {
	if len(rows) == 0{
		return rows
	}
	var result []string
	for _, row := range rows {
		results := strings.TrimRight(row, " ")
		result = append(result, results)
	}
	return result
}
