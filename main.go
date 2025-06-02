package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	readFile()
}

func readFile() {
	if len(os.Args) < 2 {
		fmt.Println("Usage 1 argument go run main.go <argument>")
		return
	}

	filename := os.Args[1]
	file, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("Erreur ", err)
		return
	}

	values := strings.Split(string(file), "\n")
	var operators []float64
	for _, value := range values {
		value = strings.TrimSpace(strings.ReplaceAll(value, ",", "."))
		if value == "" {
			continue
		}
		operator, err := strconv.ParseFloat(value, 64)
		if err != nil {
			fmt.Printf("Valeur Invalide : %q \n", value)
			continue
		}
		operators = append(operators, operator)
	}

	fmt.Println("parse int slice :", operators)

	count := numberOfOperators(operators)
	fmt.Println("Number of valid values", count)

	averageTotal := average(operators)
	fmt.Println("Average", averageTotal)
	medianTotal := median(operators)
	fmt.Println("Median", medianTotal)
	varianceTotal := variance(operators)
	fmt.Println("Variance", varianceTotal)

}

func numberOfOperators(slice []float64) int {
	return len(slice)
}
func average(slice []float64) float64 {
	var sum float64 = 0

	if len(slice) == 0 {
		fmt.Println("Erreur data .txt est  vide")
	}

	for _, value := range slice {
		sum += value
	}
	average := sum / float64(numberOfOperators(slice))
	return average

}

func median(slice []float64) float64 {
	if len(slice) == 0 {
		fmt.Println("Erreur data.txt est vide")
	}
	copySlice := make([]float64, len(slice))
	copy(copySlice, slice)
	sort.Float64s(copySlice)

	n := len(copySlice)
	if n%2 == 1 {
		return copySlice[n/2]
	} else {
		return (copySlice[n/2-1] + copySlice[n/2]) / 2
	}

}

func variance(slice []float64) float64 {
	if len(slice) == 0 {
		fmt.Println("Erreur Data.txt est vide")
	}

	mean := average(slice)
	var sum float64 = 0

	for _, value := range slice {
		diff := value - mean
		sum += diff * diff
	}

	return sum / float64(len(slice))

}

func standardDeviation(slice []float64) float64 {

}
