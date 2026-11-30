package impl

import (
	"fmt"
	"strings"
)

type SubArray struct {
	subarray string
}

func PrintAllSubArrays(arr []int) map[SubArray]int {
	subArrayLenMap := make(map[SubArray]int)

	for i := 0; i < len(arr); i++ {
		for j := i; j < len(arr); j++ {
			values := make([]string, j-i+1)
			for k, value := range arr[i : j+1] {
				values[k] = fmt.Sprintf("%d", value)
			}

			subArray := SubArray{subarray: strings.Join(values, ",")}
			subArrayLenMap[subArray] = len(arr[i : j+1])
		}
	}
	// Print length of subArray variable
	return subArrayLenMap
}
