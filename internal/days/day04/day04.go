package day04

import (
	"strconv"
	"strings"

	"github.com/hurstg02/adventOfCode2026/internal/parse"
	"github.com/hurstg02/adventOfCode2026/internal/solution"
)

type Solution struct{}

func init() { solution.Register(4, Solution{}) }

func (Solution) Part1(input string) (string, error) {
	barcodes := parse.Lines(input)
	totalInstcutions := 0
	for _, barcode := range barcodes {
		barcode = strings.Trim(barcode, "?")
		// barcode is empty (assuming it was all ?s) so we can skip it
		if len(barcode) == 0 {
			totalInstcutions++
			continue
		}
		totalInstcutions += findMinimumCycle(barcode)
	}
	return strconv.Itoa(totalInstcutions), nil
}

func (Solution) Part2(input string) (string, error) {
	barcodes := parse.Lines(input)
	longBarcode := strings.Trim(strings.Join(barcodes, ""), "?")
	totalInstcutions := findMinimumCycle(longBarcode)
	return strconv.Itoa(totalInstcutions), nil
}

func findMinimumCycle(barcode string) int {
	for p := 1; ; p++ {
		ok := true
		group := make([]byte, p)
		for i, c := range barcode {
			if c == '?' {
				continue
			}
			if group[i%p] == 0 {
				group[i%p] = byte(c)
			} else if group[i%p] != byte(c) {
				ok = false
				break
			}
		}
		if ok {
			return p
		}
	}
}
