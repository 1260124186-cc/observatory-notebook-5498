package catalog

import "math"

func Clamp(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
func NormalizeWeight(value, maximum int) float64 {
	if maximum <= 0 {
		return 0
	}
	return math.Round(float64(value)/float64(maximum)*100) / 100
}
func WeightedAverage(values []int) float64 {
	if len(values) == 0 {
		return 0
	}
	total := 0
	for _, v := range values {
		total += v
	}
	return float64(total) / float64(len(values))
}
func Median(values []int) float64 {
	if len(values) == 0 {
		return 0
	}
	copyValues := append([]int(nil), values...)
	for i := range copyValues {
		for j := i + 1; j < len(copyValues); j++ {
			if copyValues[j] < copyValues[i] {
				copyValues[i], copyValues[j] = copyValues[j], copyValues[i]
			}
		}
	}
	mid := len(copyValues) / 2
	if len(copyValues)%2 == 1 {
		return float64(copyValues[mid])
	}
	return float64(copyValues[mid-1]+copyValues[mid]) / 2
}
func Percent(value, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(value) / float64(total) * 100
}
func IsHigh(value, total, threshold float64) bool {
	if total <= 0 {
		return false
	}
	return value/total >= threshold
}
func Sum(values []int) int {
	n := 0
	for _, v := range values {
		n += v
	}
	return n
}
func Difference(a, b []int) []int {
	out := []int{}
	for _, v := range a {
		found := false
		for _, x := range b {
			if v == x {
				found = true
				break
			}
		}
		if !found {
			out = append(out, v)
		}
	}
	return out
}
